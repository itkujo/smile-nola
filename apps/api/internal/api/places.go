package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/itkujo/smile-nola/api/internal/schema"
)

const google = "https://places.googleapis.com/v1/places"

type label struct {
	Text string `json:"text"`
}

// placesOps look venues up at Google, so the browser never sees the key.
func (s *Server) placesOps() map[string]operation {
	return map[string]operation{
		"places_autocomplete": {object(field("q", schema.Str(schema.Trimmed, schema.Min(1, "missing required query parameter q")))), s.suggest},
		"places_details": {object(field("id", schema.Str(schema.Trimmed, schema.Min(1, "missing required query parameter id"),
			schema.Match(regexp.MustCompile(`^[A-Za-z0-9_-]+$`), "malformed place id")))), s.place},
	}
}

func (s *Server) google(ctx context.Context, what, method, url, fields string, body, out any) error {
	if s.Config.PlacesKey == "" {
		return fail("unavailable", "%s is not configured", what)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var in io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		in = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, in)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", s.Config.PlacesKey)
	req.Header.Set("X-Goog-FieldMask", fields)
	res, err := s.HTTP.Do(req)
	if err != nil {
		slog.Error("Google Places did not answer", "err", err)
		return fail("unavailable", "%s unavailable", what)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 200))
		slog.Error("Google Places refused", "status", res.StatusCode, "body", string(b))
		return fail("unavailable", "%s unavailable", what)
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		slog.Error("Google Places answer not understood", "err", err)
		return fail("unavailable", "%s unavailable", what)
	}
	return nil
}

func (s *Server) suggest(c *call) (any, error) {
	var got struct {
		Suggestions []struct {
			Place *struct {
				ID     string `json:"placeId"`
				Text   label  `json:"text"`
				Format struct {
					Main      *label `json:"mainText"`
					Secondary label  `json:"secondaryText"`
				} `json:"structuredFormat"`
			} `json:"placePrediction"`
		} `json:"suggestions"`
	}
	err := s.google(c.r.Context(), "venue search", http.MethodPost, google+":autocomplete",
		"suggestions.placePrediction.placeId,suggestions.placePrediction.text,suggestions.placePrediction.structuredFormat",
		map[string]string{"input": c.in.Str("q"), "languageCode": "en", "regionCode": "US"}, &got)
	if err != nil {
		return nil, err
	}
	out := []map[string]string{}
	for _, g := range got.Suggestions {
		if g.Place == nil || g.Place.ID == "" {
			continue
		}
		main := g.Place.Text.Text
		if g.Place.Format.Main != nil {
			main = g.Place.Format.Main.Text
		}
		out = append(out, map[string]string{"placeId": g.Place.ID, "mainText": main, "secondaryText": g.Place.Format.Secondary.Text})
	}
	return map[string]any{"suggestions": out}, nil
}

type part struct {
	Long  string   `json:"longText"`
	Short string   `json:"shortText"`
	Types []string `json:"types"`
}

func (s *Server) place(c *call) (any, error) {
	var got struct {
		Name     label  `json:"displayName"`
		Parts    []part `json:"addressComponents"`
		Location struct {
			Lat float64 `json:"latitude"`
			Lng float64 `json:"longitude"`
		} `json:"location"`
	}
	if err := s.google(c.r.Context(), "venue lookup", http.MethodGet, google+"/"+c.in.Str("id"),
		"id,displayName,formattedAddress,addressComponents,location", nil, &got); err != nil {
		return nil, err
	}
	find := func(types ...string) *part {
		for _, t := range types {
			for i := range got.Parts {
				if slices.Contains(got.Parts[i].Types, t) {
					return &got.Parts[i]
				}
			}
		}
		return nil
	}
	short := func(p *part) any {
		if p == nil {
			return nil
		}
		return p.Short
	}
	var street, city any
	if route := find("route"); route != nil {
		street = route.Short
		if n := find("street_number"); n != nil {
			street = n.Short + " " + route.Short
		}
	}
	if p := find("locality", "sublocality_level_1", "postal_town"); p != nil {
		city = p.Long
	}
	return map[string]any{
		"name": got.Name.Text, "streetAddress": street, "city": city, "state": short(find("administrative_area_level_1")),
		"postalCode": short(find("postal_code")), "country": short(find("country")), "latitude": got.Location.Lat, "longitude": got.Location.Lng,
	}, nil
}
