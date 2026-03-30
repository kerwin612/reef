import { NavLink, Outlet } from 'react-router-dom'
import { LayoutDashboard, MessageSquare, Wrench, ScrollText, DollarSign, Settings2, FileText, Languages, Sun, Moon, Monitor, AlertTriangle } from 'lucide-react'
import { useI18n } from '@/lib/i18n'
import { useTheme } from '@/lib/theme'
import { ReefBrand } from '@/components/ReefBrand'

const navItems = [
  { to: '/', labelKey: 'nav.dashboard', icon: LayoutDashboard },
  { to: '/sessions', labelKey: 'nav.sessions', icon: MessageSquare },
  { to: '/tools', labelKey: 'nav.tools', icon: Wrench },
  { to: '/events', labelKey: 'nav.events', icon: AlertTriangle },
  { to: '/logs', labelKey: 'nav.logs', icon: ScrollText },
  { to: '/system-prompt', labelKey: 'nav.systemPrompt', icon: FileText },
  { to: '/pricing', labelKey: 'nav.pricing', icon: DollarSign },
  { to: '/settings', labelKey: 'nav.settings', icon: Settings2 },
]

export function Layout() {
  const { locale, setLocale, t } = useI18n()
  const { theme, setTheme } = useTheme()
  const nextTheme = theme === 'light' ? 'dark' : theme === 'dark' ? 'system' : 'light'
  const ThemeIcon = theme === 'light' ? Sun : theme === 'dark' ? Moon : Monitor

  return (
    <div className="flex h-screen overflow-hidden bg-background">
      <aside className="hidden w-56 shrink-0 border-r bg-sidebar md:flex md:flex-col">
        <div className="flex h-14 shrink-0 items-center border-b px-4">
          <NavLink to="/" end className="min-w-0">
            <ReefBrand titleClassName="text-sidebar-foreground" />
          </NavLink>
        </div>
        <nav className="flex flex-1 flex-col gap-1 overflow-y-auto p-3">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.to === '/'}
              className={({ isActive }) =>
                `flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
                  isActive
                    ? 'bg-sidebar-accent text-sidebar-accent-foreground'
                    : 'text-sidebar-foreground/70 hover:bg-sidebar-accent/50 hover:text-sidebar-foreground'
                }`
              }
            >
              <item.icon className="size-4" />
              {t(item.labelKey)}
            </NavLink>
          ))}
        </nav>
      </aside>

      <div className="flex flex-1 flex-col overflow-hidden">
        <header className="flex h-14 shrink-0 items-center border-b px-4">
          <div className="md:hidden">
            <NavLink to="/" end className="min-w-0">
              <ReefBrand />
            </NavLink>
          </div>
          <nav className="ml-6 flex gap-4 md:hidden">
            {navItems.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.to === '/'}
                className={({ isActive }) =>
                  `text-sm font-medium transition-colors ${
                    isActive ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'
                  }`
                }
              >
                {t(item.labelKey)}
              </NavLink>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-2">
            <button
              onClick={() => setTheme(nextTheme)}
              title={theme}
              className="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs font-medium transition-colors hover:bg-accent hover:text-accent-foreground"
            >
              <ThemeIcon className="size-3.5" />
            </button>
            <button
              onClick={() => setLocale(locale === 'zh-CN' ? 'en-US' : 'zh-CN')}
              className="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs font-medium transition-colors hover:bg-accent hover:text-accent-foreground"
            >
              <Languages className="size-3.5" />
              {locale === 'zh-CN' ? 'EN' : '中'}
            </button>
          </div>
        </header>
        <main className="flex-1 overflow-auto p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
