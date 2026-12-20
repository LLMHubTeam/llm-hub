// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）模型路由演示] -- LLM Hub
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'

import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { useSystemConfig } from '@/hooks/use-system-config'
import { getLobeIcon } from '@/lib/lobe-icon'

import {
  ROUTE_MODEL_KEYS,
  SHOWCASE_MODELS,
  type ShowcaseModelKey,
} from '../../lib/showcase-models'

interface ModelRoutingProps {
  selected: ShowcaseModelKey
  onSelect: (key: ShowcaseModelKey) => void
}

interface Wire {
  id: string
  d: string
  chosen: boolean
  /** The app→gateway wire animates first, gateway→model branches follow */
  input: boolean
}

function curveBetween(
  map: DOMRect,
  from: DOMRect,
  to: DOMRect,
  vertical: boolean
): string {
  const x1 = (vertical ? from.left + from.width / 2 : from.right) - map.left
  const y1 = (vertical ? from.bottom : from.top + from.height / 2) - map.top
  const x2 = (vertical ? to.left + to.width / 2 : to.left) - map.left
  const y2 = (vertical ? to.top : to.top + to.height / 2) - map.top
  const cx = (x1 + x2) / 2
  const cy = (y1 + y2) / 2
  const controls = vertical ? [x1, cy, x2, cy] : [cx, y1, cx, y2]
  return `M ${x1} ${y1} C ${controls.join(' ')} ${x2} ${y2}`
}

export function ModelRouting(props: ModelRoutingProps) {
  const { t } = useTranslation()
  const { systemName, logo } = useSystemConfig()
  const mapRef = useRef<HTMLDivElement>(null)
  const originRef = useRef<HTMLDivElement>(null)
  const hubRef = useRef<HTMLDivElement>(null)
  const [wires, setWires] = useState<Wire[]>([])
  // Packets loop once the map is seen (0 = not yet); each bump restarts the cycle.
  const [packetRun, setPacketRun] = useState(0)

  const measureWires = useCallback(() => {
    const map = mapRef.current
    const origin = originRef.current
    const hub = hubRef.current
    if (!map || !origin || !hub) return

    const mapRect = map.getBoundingClientRect()
    const hubRect = hub.getBoundingClientRect()
    // At phone width the app box stacks above the gateway, so its wire runs downward.
    const stacked = window.matchMedia('(max-width: 680px)').matches
    const next: Wire[] = [
      {
        id: 'input',
        d: curveBetween(
          mapRect,
          origin.getBoundingClientRect(),
          hubRect,
          stacked
        ),
        chosen: true,
        input: true,
      },
    ]
    map.querySelectorAll<HTMLElement>('[data-route]').forEach((target) => {
      next.push({
        id: target.dataset.route ?? '',
        d: curveBetween(
          mapRect,
          hubRect,
          target.getBoundingClientRect(),
          false
        ),
        chosen: target.dataset.route === props.selected,
        input: false,
      })
    })
    setWires(next)
  }, [props.selected])

  useLayoutEffect(() => {
    measureWires()
  }, [measureWires])

  useEffect(() => {
    const map = mapRef.current
    if (!map) return
    const observer = new ResizeObserver(() => measureWires())
    observer.observe(map)
    return () => observer.disconnect()
  }, [measureWires])

  useEffect(() => {
    const map = mapRef.current
    if (!map || typeof IntersectionObserver === 'undefined') return
    const observer = new IntersectionObserver(
      (entries) => {
        if (!entries.some((entry) => entry.isIntersecting)) return
        setPacketRun((run) => run + 1)
        observer.disconnect()
      },
      { threshold: 0.35 }
    )
    observer.observe(map)
    return () => observer.disconnect()
  }, [])

  const selectRoute = (key: ShowcaseModelKey) => {
    props.onSelect(key)
    setPacketRun((run) => run + 1)
  }

  return (
    <section
      id='models'
      className='hl-section hl-wrap'
      aria-labelledby='routing-title'
    >
      <h2 id='routing-title' className='hl-h2'>
        {t('Model routing')}
      </h2>
      <div className='hl-route-panel'>
        <div ref={mapRef} className='hl-route-map'>
          <svg className='hl-wires' aria-hidden='true'>
            <g>
              {wires.map((wire) => (
                <path
                  key={wire.id}
                  d={wire.d}
                  className={wire.chosen ? 'hl-wire hl-chosen' : 'hl-wire'}
                />
              ))}
              {packetRun > 0 &&
                wires
                  .filter((wire) => wire.chosen)
                  .map((wire) => (
                    <path
                      // Re-keying restarts the packet animation.
                      key={`${props.selected}-${packetRun}-${wire.id}`}
                      d={wire.d}
                      pathLength={1}
                      className={
                        wire.input ? 'hl-packet' : 'hl-packet hl-branch-packet'
                      }
                    />
                  ))}
            </g>
          </svg>
          <div ref={originRef} className='hl-source-box'>
            <b>{t('Your app')}</b>
            <code>POST /v1/chat/completions</code>
          </div>
          <div ref={hubRef} className='hl-hub-box'>
            {logo && <img src={logo} alt='' />}
            <b>{systemName}</b>
          </div>
          <ToggleGroup
            className='hl-destinations'
            aria-label={t('Choose a target model')}
            orientation='vertical'
            spacing={2}
            value={[props.selected]}
            onValueChange={(values) => {
              // Pressing the chosen model again replays the route, as in the design.
              const next = values.find((value) => value !== props.selected)
              selectRoute((next as ShowcaseModelKey) ?? props.selected)
            }}
          >
            {ROUTE_MODEL_KEYS.map((key) => {
              const model = SHOWCASE_MODELS[key]
              return (
                <ToggleGroupItem
                  key={key}
                  value={key}
                  data-route={key}
                  className='hl-destination'
                >
                  {getLobeIcon(model.icon, 21)}
                  {model.name}
                </ToggleGroupItem>
              )
            })}
          </ToggleGroup>
        </div>
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）模型路由演示] -- LLM Hub
