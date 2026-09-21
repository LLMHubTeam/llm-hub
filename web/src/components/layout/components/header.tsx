import { SidebarTrigger } from '@/components/ui/sidebar'
import { cn } from '@/lib/utils'

type HeaderProps = React.HTMLAttributes<HTMLElement>

export function Header({ className, children, ...props }: HeaderProps) {
  return (
    <header
      className={cn(
        'bg-background/78 border-border/70 sticky top-0 z-40 h-[var(--app-header-height,3.5rem)] w-full shrink-0 border-b backdrop-blur-xl',
        className
      )}
      {...props}
    >
      <div className='mx-auto flex h-full w-full items-center gap-1.5 px-2.5 sm:gap-2 sm:px-4'>
        <SidebarTrigger variant='ghost' className='size-8' />
        {children}
      </div>
    </header>
  )
}
