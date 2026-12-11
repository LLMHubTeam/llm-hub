// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）应用场景] -- LLM Hub
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import balloonPushIn from '@/assets/home/balloon-push-in.webp'
import balloonTracking from '@/assets/home/balloon-tracking.webp'
import balloonWide from '@/assets/home/balloon-wide.webp'
import bottleCool from '@/assets/home/bottle-cool.webp'
import bottleWarm from '@/assets/home/bottle-warm.webp'

interface UseCase {
  title: string
  description: string
  artLabel: string
  artClassName: string
  art: ReactNode
}

export function UseCases() {
  const { t } = useTranslation()

  const cases: UseCase[] = [
    {
      title: t('Everyday chat'),
      description: t(
        'Turn meeting notes into to-dos, then ask about owners and due dates anytime.'
      ),
      artLabel: t('A chat that turns meeting notes into two to-dos'),
      artClassName: 'hl-art-chat',
      art: (
        <div className='hl-chat-mini'>
          <div className='hl-chat-ask'>
            {t('Organize the to-dos from this meeting')}
          </div>
          <div className='hl-chat-answer'>
            <b>{t('Meeting to-dos')}</b>
            <span>☑　{t('Organize interview notes')}</span>
            <span>▢　{t('Confirm the prototype by Friday')}</span>
          </div>
        </div>
      ),
    },
    {
      title: t('Coding'),
      description: t(
        'Locate bugs from error messages, compare code before and after a fix, and add tests.'
      ),
      artLabel: t('A code diff in an editor that adds null handling'),
      artClassName: 'hl-art-code',
      art: (
        <div className='hl-diff-mini'>
          <div className='hl-diff-bar'>
            <i />
            <i />
            <i />
            <span>profile.js</span>
          </div>
          <code>{'function displayName(user) {'}</code>
          <code className='hl-minus'>−　return user.name;</code>
          <code className='hl-plus'>
            {`+　return user?.name ?? ${JSON.stringify(t('Guest'))};`}
          </code>
          <code>{'}'}</code>
        </div>
      ),
    },
    {
      title: t('AI video creation'),
      description: t(
        'Break a story into shots and generate clips from scene, action and camera prompts.'
      ),
      artLabel: t(
        'Three consecutive shots of the same hot-air balloon, from far to near'
      ),
      artClassName: 'hl-art-film',
      art: (
        <div className='hl-film-mini'>
          {[
            { src: balloonWide, label: t('Wide shot') },
            { src: balloonTracking, label: t('Tracking shot') },
            { src: balloonPushIn, label: t('Push in') },
          ].map((frame) => (
            <div key={frame.src}>
              <img src={frame.src} alt='' loading='lazy' />
              <small>{frame.label}</small>
            </div>
          ))}
        </div>
      ),
    },
    {
      title: t('Ad creative'),
      description: t(
        'Pair one product with different headlines and visuals to compare ad ideas.'
      ),
      artLabel: t('A creative poster of a blue bottle with a summer headline'),
      artClassName: 'hl-art-ad',
      art: (
        <div className='hl-ad-mini'>
          <img src={bottleCool} alt='' loading='lazy' />
          <b>
            {t('Fresh and clear')}
            <br />
            {t('all summer')}
          </b>
        </div>
      ),
    },
    {
      title: t('Knowledge base Q&A'),
      description: t(
        'Retrieve relevant passages from product manuals and answer with citations.'
      ),
      artLabel: t(
        'A passage retrieved from a product manual, cited in the answer'
      ),
      artClassName: 'hl-art-docs',
      art: (
        <div className='hl-docs-mini'>
          <div className='hl-doc-sheet'>
            <b>{t('Product manual')}</b>
            <i />
            <i />
            <i />
          </div>
          <span>→</span>
          <div className='hl-doc-result'>
            <b>{t('How do I reset the device?')}</b>
            <small>{t('Hold the reset button for 5 seconds.')}</small>
            <em>{t('Source · Manual § 3.2')}</em>
          </div>
        </div>
      ),
    },
    {
      title: t('E-commerce product images'),
      description: t(
        'Start from one product reference photo and try displays in different color tones.'
      ),
      artLabel: t(
        'The same bottle shot in cool and warm studios, side by side'
      ),
      artClassName: 'hl-art-shop',
      art: (
        <div className='hl-shop-mini'>
          <img src={bottleCool} alt='' loading='lazy' />
          <img src={bottleWarm} alt='' loading='lazy' />
        </div>
      ),
    },
  ]

  return (
    <section
      id='use-cases'
      className='hl-use-cases'
      aria-labelledby='use-cases-title'
    >
      <div className='hl-wrap'>
        <h2 id='use-cases-title' className='hl-h2'>
          {t('AI use cases')}
        </h2>
        <div className='hl-case-grid'>
          {cases.map((item) => (
            <article key={item.title}>
              <div
                className={`hl-case-art ${item.artClassName}`}
                role='img'
                aria-label={item.artLabel}
              >
                {item.art}
              </div>
              <div className='hl-case-caption'>
                <h3>{item.title}</h3>
                <p>{item.description}</p>
              </div>
            </article>
          ))}
        </div>
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）应用场景] -- LLM Hub
