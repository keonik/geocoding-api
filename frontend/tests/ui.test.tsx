import { describe, expect, test } from 'bun:test'
import { act, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import { renderToStaticMarkup as renderStatic } from 'react-dom/server'
import { Bar, BarChart, CartesianGrid, Cell, Legend, Line, LineChart, Pie, PieChart, Tooltip, XAxis, YAxis } from 'recharts'
import { Activity, BarChart3, CheckCircle, CheckCircle2, Loader2, XCircle } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogTrigger } from '@/components/ui/dialog'
import { DropdownMenu, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Label } from '@/components/ui/label'
import { Progress } from '@/components/ui/progress'
import { Select, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Toaster } from '@/components/ui/toaster'

async function mount(node: ReactNode) {
  const el = document.createElement('div')
  document.body.append(el)
  const root = createRoot(el)
  await act(async () => root.render(node))
  const html = el.innerHTML
  await act(async () => root.unmount())
  el.remove()
  return html
}

describe('cn (clsx + tailwind-merge)', () => {
  test('later classes win conflicts', () => {
    expect(cn('px-4 py-2', 'px-3')).toBe('py-2 px-3')
    expect(cn('h-10 w-10', { hidden: false }, 'h-1')).toBe('w-10 h-1')
    expect(cn('bg-primary text-primary-foreground', 'bg-destructive')).toBe('text-primary-foreground bg-destructive')
    expect(cn('font-semibold leading-none tracking-tight', 'text-sm font-medium')).toBe('tracking-tight text-sm font-medium')
  })

  test('button variant classes merge with a className override', () => {
    const html = renderStatic(<Button size="sm" className="w-full px-8">Go</Button>)
    expect(html).toContain('h-9 rounded-md w-full px-8')
    expect(html).not.toContain('px-3')
  })
})

describe('radix components', () => {
  test('Slot passes button props to its child', () => {
    const html = renderStatic(<Button asChild variant="link"><a href="/keys">Keys</a></Button>)
    expect(html).toStartWith('<a ')
    expect(html).toContain('href="/keys"')
    expect(html).toMatch(/class="[^"]*text-primary underline-offset-4/)
  })

  test('Checkbox renders its state', () => {
    const checked = renderStatic(<Checkbox checked aria-label="all" />)
    expect(checked).toContain('role="checkbox"')
    expect(checked).toContain('aria-checked="true"')
    expect(checked).toContain('data-state="checked"')
    expect(checked).toContain('<svg')
    expect(renderStatic(<Checkbox checked={false} />)).toContain('data-state="unchecked"')
  })

  test('Label renders a label for its control', () => {
    const html = renderStatic(<Label htmlFor="email">Email</Label>)
    expect(html).toStartWith('<label ')
    expect(html).toContain('for="email"')
  })

  test('Progress fills to its value', () => {
    const html = renderStatic(<Progress value={40} />)
    expect(html).toContain('role="progressbar"')
    expect(html).toContain('translateX(-60%)')
  })

  test('Tabs show only the active panel', () => {
    const html = renderStatic(
      <Tabs value="analytics">
        <TabsList>
          <TabsTrigger value="users">Users</TabsTrigger>
          <TabsTrigger value="analytics">Analytics</TabsTrigger>
        </TabsList>
        <TabsContent value="users">user list</TabsContent>
        <TabsContent value="analytics">charts</TabsContent>
      </Tabs>,
    )
    expect(html).toContain('role="tablist"')
    expect(html).toMatch(/aria-selected="true"[^>]*data-state="active"[^>]*>Analytics/)
    expect(html).toContain('charts')
    expect(html).not.toContain('user list')
  })

  test('Select renders a combobox trigger with its chevron', () => {
    const html = renderStatic(
      <Select value="pending">
        <SelectTrigger><SelectValue placeholder="Filter" /></SelectTrigger>
      </Select>,
    )
    expect(html).toContain('role="combobox"')
    expect(html).toContain('<svg')
  })

  test('Dialog and DropdownMenu triggers render closed', () => {
    const dialog = renderStatic(<Dialog open={false}><DialogTrigger>Upload</DialogTrigger></Dialog>)
    expect(dialog).toContain('aria-haspopup="dialog"')
    expect(dialog).toContain('data-state="closed"')
    const menu = renderStatic(<DropdownMenu><DropdownMenuTrigger>Theme</DropdownMenuTrigger></DropdownMenu>)
    expect(menu).toContain('aria-haspopup="menu"')
    expect(menu).toContain('data-state="closed"')
  })
})

describe('lucide-react', () => {
  test('icons the app imports render as hidden svgs', () => {
    for (const Icon of [Activity, BarChart3, CheckCircle, CheckCircle2, Loader2, XCircle]) {
      const html = renderStatic(<Icon className="h-4 w-4" />)
      expect(html).toMatch(/^<svg [^>]*class="lucide [^"]*h-4 w-4"/)
      expect(html).toContain('aria-hidden="true"')
    }
  })
})

describe('sonner', () => {
  test('Toaster renders its region', () => {
    expect(renderStatic(<Toaster />)).toContain('aria-label="Notifications')
  })
})

describe('recharts', () => {
  const daily = [
    { date: '2026-11-30', total: 12, errors: 1 },
    { date: '2026-12-01', total: 20, errors: 3 },
  ]

  test('line chart draws both series with axes and legend', async () => {
    const html = await mount(
      <LineChart width={600} height={300} data={daily}>
        <CartesianGrid strokeDasharray="3 3" />
        <XAxis dataKey="date" />
        <YAxis />
        <Tooltip />
        <Legend />
        <Line type="monotone" dataKey="total" stroke="red" name="Total" isAnimationActive={false} />
        <Line type="monotone" dataKey="errors" stroke="blue" name="Errors" isAnimationActive={false} />
      </LineChart>,
    )
    expect(html.match(/class="recharts-curve recharts-line-curve"/g)).toHaveLength(2)
    expect(html).toContain('2026-12-01')
    expect(html).toContain('Total')
    expect(html).toContain('Errors')
  })

  test('bar chart draws a bar per row', async () => {
    const html = await mount(
      <BarChart width={600} height={300} data={[{ endpoint: '/zip', total: 5 }, { endpoint: '/city', total: 9 }]}>
        <XAxis dataKey="endpoint" angle={-45} textAnchor="end" height={100} />
        <YAxis />
        <Bar dataKey="total" fill="red" isAnimationActive={false} />
      </BarChart>,
    )
    expect(html.match(/class="recharts-rectangle"/g)).toHaveLength(2)
    expect(html).toContain('/city')
  })

  test('pie chart draws a sector per cell with labels', async () => {
    const html = await mount(
      <PieChart width={400} height={300}>
        <Pie
          data={[{ name: 'Success', value: 90 }, { name: 'Errors', value: 10 }]}
          cx="50%"
          cy="50%"
          labelLine={false}
          label={({ name, percent }) => `${name}: ${((percent ?? 0) * 100).toFixed(0)}%`}
          outerRadius={80}
          dataKey="value"
          isAnimationActive={false}
        >
          <Cell fill="green" />
          <Cell fill="red" />
        </Pie>
      </PieChart>,
    )
    expect(html.match(/class="recharts-sector"/g)).toHaveLength(2)
    expect(html).toContain('Success: 90%')
    expect(html).toContain('Errors: 10%')
  })
})
