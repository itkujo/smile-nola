// Package catalog holds the package builder's prices and works out totals.
// The website reads the same catalog.json, so both always show one price.
package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed catalog.json
var raw []byte

// Package is one bookable package.
type Package struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceCents  int64  `json:"priceCents"`
	PriceType   string `json:"priceType"`
	Description string `json:"description"`
}

// Addon is one extra. PriceCents is nil when it is always custom quoted.
type Addon struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PriceCents *int64 `json:"priceCents"`
	PriceType  string `json:"priceType"`
	QtyMax     *int64 `json:"qtyMax"`
}

// Collection is one of the five service lines.
type Collection struct {
	ID           string    `json:"id"`
	DisplayName  string    `json:"displayName"`
	DisplayOrder int       `json:"displayOrder"`
	Packages     []Package `json:"packages"`
	Addons       []Addon   `json:"addons"`
	Rules        struct {
		ProjectMinimumCents      int64    `json:"projectMinimumCents"`
		MinimumExceptionAddonIDs []string `json:"minimumExceptionAddonIds"`
	} `json:"rules"`
}

// Collections is the catalog in display order.
var Collections = func() []Collection {
	var list []Collection
	if err := json.Unmarshal(raw, &list); err != nil {
		panic("catalog.json: " + err.Error())
	}
	slices.SortStableFunc(list, func(a, b Collection) int { return a.DisplayOrder - b.DisplayOrder })
	return list
}()

// Find returns a collection, or nil.
func Find(id string) *Collection {
	for i := range Collections {
		if Collections[i].ID == id {
			return &Collections[i]
		}
	}
	return nil
}

// Package returns one of the collection's packages, or nil.
func (c *Collection) Package(id string) *Package {
	for i := range c.Packages {
		if c.Packages[i].ID == id {
			return &c.Packages[i]
		}
	}
	return nil
}

// Addon returns one of the collection's add-ons, or nil.
func (c *Collection) Addon(id string) *Addon {
	for i := range c.Addons {
		if c.Addons[i].ID == id {
			return &c.Addons[i]
		}
	}
	return nil
}

// SelectedPackage is a package someone picked.
type SelectedPackage struct {
	CollectionID string `json:"collectionId"`
	PackageID    string `json:"packageId"`
}

// SelectedAddon is an add-on someone picked.
type SelectedAddon struct {
	CollectionID string `json:"collectionId"`
	AddonID      string `json:"addonId"`
	Qty          int64  `json:"qty"`
}

// Selections is everything someone picked in the builder.
type Selections struct {
	Collections []string          `json:"collections"`
	Packages    []SelectedPackage `json:"packages"`
	Addons      []SelectedAddon   `json:"addons"`
}

// ParseSelections reads stored selections; damaged text reads as empty.
func ParseSelections(s string) Selections {
	var sel Selections
	if json.Unmarshal([]byte(s), &sel) != nil {
		return Selections{}
	}
	return sel
}

// Quoted is an add-on whose final price is agreed separately.
type Quoted struct {
	CollectionID       string `json:"collectionId"`
	AddonID            string `json:"addonId"`
	Label              string `json:"label"`
	StartingPriceCents *int64 `json:"startingPriceCents"`
}

// Warning is shown with the total; it never blocks a submission.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Result is a computed total.
type Result struct {
	SubtotalCents int64
	Quoted        []Quoted
	Warnings      []Warning
}

// Error says why selections cannot be priced.
type Error struct{ Code, Details string }

func (e *Error) Error() string { return e.Details }

func bad(code, format string, a ...any) *Error { return &Error{code, fmt.Sprintf(format, a...)} }

// Compute prices selections from the catalog; totals sent by a client are never used.
func Compute(sel Selections) (*Result, *Error) {
	for _, id := range sel.Collections {
		if Find(id) == nil {
			return nil, bad("unknown_collection", "%s", id)
		}
	}
	r := &Result{}
	for _, p := range sel.Packages {
		if !slices.Contains(sel.Collections, p.CollectionID) {
			return nil, bad("unknown_selection", "package %s belongs to unselected collection %s", p.PackageID, p.CollectionID)
		}
		pkg := Find(p.CollectionID).Package(p.PackageID)
		if pkg == nil {
			return nil, bad("unknown_selection", "package %s", p.PackageID)
		}
		r.SubtotalCents += pkg.PriceCents
	}
	for _, s := range sel.Addons {
		if !slices.Contains(sel.Collections, s.CollectionID) {
			return nil, bad("unknown_selection", "addon %s belongs to unselected collection %s", s.AddonID, s.CollectionID)
		}
		a := Find(s.CollectionID).Addon(s.AddonID)
		switch {
		case a == nil:
			return nil, bad("unknown_selection", "addon %s", s.AddonID)
		case s.Qty < 1:
			return nil, bad("invalid_qty", "%s qty=%d", s.AddonID, s.Qty)
		case a.QtyMax != nil && s.Qty > *a.QtyMax:
			return nil, bad("qty_exceeds_max", "%s qty=%d max=%d", s.AddonID, s.Qty, *a.QtyMax)
		case a.PriceType != "fixed":
			r.Quoted = append(r.Quoted, Quoted{s.CollectionID, s.AddonID, a.Name, a.PriceCents})
		case a.PriceCents != nil:
			r.SubtotalCents += *a.PriceCents * s.Qty
		}
	}
	for _, id := range sel.Collections {
		if belowMinimum(Find(id), sel, r.SubtotalCents) {
			r.Warnings = append(r.Warnings, Warning{"project-minimum-not-met",
				"This selection requires a $2,000 total Smile NOLA project minimum. Add a package from another collection, or expand this one, to clear the floor."})
			break
		}
	}
	return r, nil
}

// belowMinimum applies a collection's project minimum. Some add-ons may be
// booked on their own without it.
func belowMinimum(c *Collection, sel Selections, subtotal int64) bool {
	if subtotal >= c.Rules.ProjectMinimumCents {
		return false
	}
	if slices.ContainsFunc(sel.Packages, func(p SelectedPackage) bool { return p.CollectionID == c.ID }) {
		return true
	}
	picked := 0
	for _, a := range sel.Addons {
		if a.CollectionID != c.ID {
			continue
		}
		if !slices.Contains(c.Rules.MinimumExceptionAddonIDs, a.AddonID) {
			return true
		}
		picked++
	}
	return picked == 0
}

// Dollars renders cents as "$1,234.5" (no trailing zeros).
func Dollars(cents int64) string {
	whole := strconv.FormatInt(cents/100, 10)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if frac := strings.TrimRight(fmt.Sprintf("%02d", cents%100), "0"); frac != "" {
		whole += "." + frac
	}
	return "$" + whole
}
