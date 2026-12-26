import { useEffect, useRef } from 'react'
import s from './ParticleField.module.css'

interface Props {
  count?: number
  zIndex?: number
}

const rand = (min: number, max: number) => Math.random() * (max - min) + min

function spawn(width: number, height: number, initial: boolean) {
  return {
    x: rand(0, width),
    y: initial ? rand(-40, height) : height + rand(0, 60),
    vx: rand(-0.1, 0.1),
    vy: rand(-0.7, -0.25),
    r: rand(0.4, 1.7),
    life: rand(0, 1),
    lifeSpeed: rand(0.0006, 0.0018),
    swayAmp: rand(0.05, 0.22),
    swayFreq: rand(0.004, 0.014),
    swayPhase: rand(0, Math.PI * 2),
  }
}

/**
 * Fine gold motes drifting up behind a hero, like embers from a sparkler.
 * Fills a parent with `position: relative`. Off when reduced motion is set.
 */
export function ParticleField({ count = 70, zIndex = 1 }: Props) {
  const ref = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    const canvas = ref.current
    const parent = canvas?.parentElement
    const ctx = canvas?.getContext('2d')
    if (!canvas || !parent || !ctx) return
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return

    let width = 0
    let height = 0
    let particles: Array<ReturnType<typeof spawn>> = []
    let last = performance.now()
    let frame = 0
    let resizing: ReturnType<typeof setTimeout>

    const reset = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2)
      const rect = parent.getBoundingClientRect()
      width = rect.width || window.innerWidth
      height = Math.max(rect.height, window.innerHeight)
      canvas.width = Math.round(width * dpr)
      canvas.height = Math.round(height * dpr)
      canvas.style.width = `${width}px`
      canvas.style.height = `${height}px`
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
      particles = Array.from({ length: count }, () =>
        spawn(width, height, true),
      )
    }

    const dot = (x: number, y: number, r: number) => {
      ctx.beginPath()
      ctx.arc(x, y, r, 0, Math.PI * 2)
      ctx.fill()
    }

    const tick = (now: number) => {
      const dt = Math.min(now - last, 50)
      last = now
      ctx.clearRect(0, 0, width, height)
      for (const p of particles) {
        p.x +=
          p.vx + Math.sin(now * p.swayFreq + p.swayPhase) * p.swayAmp * 0.04
        p.y += p.vy * (dt / 16.67)
        p.life += p.lifeSpeed
        if (p.y < -20 || p.life > 1.6) {
          Object.assign(p, spawn(width, height, false))
          continue
        }
        const a = Math.sin(Math.min(p.life, 1) * Math.PI) * 0.55
        const glow = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, p.r * 4)
        glow.addColorStop(0, `rgba(255, 213, 121, ${a})`)
        glow.addColorStop(0.4, `rgba(212, 175, 55, ${a * 0.6})`)
        glow.addColorStop(1, 'rgba(212, 175, 55, 0)')
        ctx.fillStyle = glow
        dot(p.x, p.y, p.r * 4)
        ctx.fillStyle = `rgba(246, 231, 200, ${a})`
        dot(p.x, p.y, p.r)
      }
      frame = requestAnimationFrame(tick)
    }

    const onResize = () => {
      clearTimeout(resizing)
      resizing = setTimeout(reset, 150)
    }

    // One frame later the parent has its real height.
    frame = requestAnimationFrame(() => {
      reset()
      frame = requestAnimationFrame(tick)
    })
    window.addEventListener('resize', onResize)
    return () => {
      cancelAnimationFrame(frame)
      clearTimeout(resizing)
      window.removeEventListener('resize', onResize)
    }
  }, [count])

  return (
    <canvas
      ref={ref}
      className={s.snParticles}
      aria-hidden="true"
      style={{ zIndex }}
    />
  )
}
