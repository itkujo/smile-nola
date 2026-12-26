import s from './Build.module.css'
import type { BuilderProps } from '@/components/builder/Builder'
import { Builder } from '@/components/builder/Builder'
import { LogoMark } from '@/components/brand/LogoMark'
import { A } from '@/components/A'

/** /build: the package builder, with only the logo so the page stays quiet. */
export function Build({ invite }: BuilderProps) {
  return (
    <>
      <main id="main" className={s.buildShell}>
        <div className={s.buildTopbar}>
          <A
            href="/"
            className={s.buildTopbarBrand}
            aria-label="Smile NOLA — back to home"
          >
            <LogoMark variant="full-gold" width={120} label="" />
          </A>
        </div>

        <Builder invite={invite} />
      </main>
    </>
  )
}
