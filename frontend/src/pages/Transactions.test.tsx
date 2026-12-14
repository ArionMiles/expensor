import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { useLocation } from 'react-router-dom'
import { Transactions } from './Transactions'
import { renderWithProviders } from '@/test/render'

const transactionFixtures = vi.hoisted(() => {
  const coffee = {
    id: 'tx-1',
    message_id: 'msg-1',
    amount: 1250,
    currency: 'USD',
    timestamp: '2026-04-10T12:30:00Z',
    merchant_info: 'Corner Coffee',
    category: 'Food',
    bucket: 'Needs',
    source: { type: 'Credit Card', label: 'HDFC Credit Card', bank: 'HDFC' },
    description: 'Coffee beans',
    labels: ['Groceries'],
    muted: false,
    muted_by_merchant: false,
    created_at: '2026-04-10T12:30:00Z',
    updated_at: '2026-04-10T12:30:00Z',
  }

  const rent = {
    id: 'tx-2',
    message_id: 'msg-2',
    amount: 240000,
    currency: 'USD',
    timestamp: '2026-04-01T08:00:00Z',
    merchant_info: 'City Apartments',
    category: 'Housing',
    bucket: 'Needs',
    source: { type: 'UPI', label: 'ICICI UPI', bank: 'ICICI' },
    description: 'April rent',
    labels: ['Rent'],
    muted: false,
    muted_by_merchant: false,
    created_at: '2026-04-01T08:00:00Z',
    updated_at: '2026-04-01T08:00:00Z',
  }

  const pharmacy = {
    id: 'tx-3',
    message_id: 'msg-3',
    amount: 3200,
    currency: 'USD',
    timestamp: '2026-04-05T09:15:00Z',
    merchant_info: 'Neighborhood Pharmacy',
    category: 'Health',
    bucket: 'Needs',
    source: { type: 'Debit Card', label: 'SBI Debit Card', bank: 'SBI' },
    description: 'Medicine',
    labels: ['Health'],
    muted: false,
    muted_by_merchant: false,
    created_at: '2026-04-05T09:15:00Z',
    updated_at: '2026-04-05T09:15:00Z',
  }

  const storeTransactions = Array.from({ length: 21 }, (_, index) => ({
    ...coffee,
    id: `store-tx-${index + 1}`,
    merchant_info: `Store ${index + 1}`,
  }))

  return {
    allTransactions: [coffee, pharmacy, rent],
    foodTransactions: [coffee],
    housingTransactions: [rent],
    creditCardTransactions: [coffee],
    searchCoffeeTransactions: [coffee],
    searchRentTransactions: [rent],
    searchStorePages: [storeTransactions.slice(0, 20), storeTransactions.slice(20)],
    searchStoreTotal: storeTransactions.length,
  }
})

vi.mock('@/api/queries', () => ({
  useBanks: () => ({ data: [], isLoading: false }),
  useBulkIgnoreMerchants: () => ({ mutate: vi.fn(), isPending: false }),
  useBulkIgnoreTransactions: () => ({ mutate: vi.fn(), isPending: false }),
  useBuckets: () => ({
    data: [{ name: 'Needs', description: 'Essential spending', is_default: false }],
    isLoading: false,
  }),
  useCategorizeMerchant: () => ({ mutate: vi.fn(), isPending: false }),
  useCategories: () => ({
    data: [
      { name: 'Food', description: 'Food spending', is_default: false },
      { name: 'Housing', description: 'Housing spending', is_default: false },
    ],
    isLoading: false,
  }),
  useFacets: () => ({
    data: {
      sources: ['HDFC Credit Card', 'ICICI UPI'],
      source_types: ['Credit Card', 'UPI'],
      banks: ['HDFC', 'ICICI'],
      categories: ['Food', 'Housing'],
      currencies: ['USD'],
      labels: ['Groceries', 'Rent'],
      buckets: ['Needs'],
    },
    isLoading: false,
  }),
  useIgnoreByMerchant: () => ({ mutate: vi.fn(), isPending: false }),
  useIgnoreTransaction: () => ({ mutate: vi.fn(), isPending: false }),
  useTransactions: (
    filters: {
      category?: string
      source_type?: string
      bank?: string
      page: number
    },
    searchQuery: string,
  ) => {
    const normalizedQuery = searchQuery.toLowerCase()
    const transactions =
      normalizedQuery === 'store'
        ? transactionFixtures.searchStorePages[filters.page - 1]
        : normalizedQuery === 'coffee'
          ? transactionFixtures.searchCoffeeTransactions
          : normalizedQuery === 'rent'
            ? transactionFixtures.searchRentTransactions
            : filters.category === 'Housing'
              ? transactionFixtures.housingTransactions
              : filters.category === 'Food'
                ? transactionFixtures.foodTransactions
                : filters.source_type === 'Credit Card' || filters.bank === 'HDFC'
                  ? transactionFixtures.creditCardTransactions
                  : transactionFixtures.allTransactions

    const totalAmount = transactions.reduce((sum, transaction) => sum + transaction.amount, 0)

    return {
      data: {
        transactions,
        total:
          normalizedQuery === 'store' ? transactionFixtures.searchStoreTotal : transactions.length,
        total_amount: totalAmount,
        base_currency: 'USD',
      },
      isLoading: false,
      isFetching: false,
      error: null,
    }
  },
  useUpdateTransactionDescription: () => ({ mutate: vi.fn(), isPending: false }),
  useUpdateTransactionFields: () => ({ mutate: vi.fn(), isPending: false }),
  useTimeFormat: () => ({ data: 'HH:mm', isLoading: false }),
  useTimezone: () => ({ data: 'UTC', isLoading: false }),
}))

vi.mock('@/components/DateRangePicker', () => ({
  DateRangePicker: ({
    value,
    onChange,
  }: {
    value: { from?: Date; to?: Date }
    onChange: (range: { from?: Date; to?: Date }) => void
  }) => (
    <button type="button" aria-label="Select date range" onClick={() => onChange(value)}>
      Date range
    </button>
  ),
}))

vi.mock('@/components/FilterCombobox', () => ({
  FilterCombobox: ({
    value,
    onChange,
    placeholder,
    label,
  }: {
    value: string
    onChange: (value: string) => void
    placeholder: string
    label: string
  }) => (
    <input
      aria-label={label}
      placeholder={placeholder}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  ),
}))

vi.mock('@/components/LabelSearch', () => ({
  LabelSearch: ({ value, onChange }: { value: string; onChange: (value: string) => void }) => (
    <input
      aria-label="Filter by label"
      placeholder="Label"
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  ),
}))

vi.mock('@/components/InlineSelect', () => ({
  InlineSelect: ({ value }: { value: string }) => <span>{value}</span>,
}))

vi.mock('@/components/LabelCombobox', () => ({
  LabelCombobox: () => <span>Labels</span>,
}))

function LocationProbe() {
  const location = useLocation()
  return <output data-testid="location">{`${location.pathname}${location.search}`}</output>
}

function renderTransactions(route = '/transactions') {
  return renderWithProviders(
    <>
      <Transactions />
      <LocationProbe />
    </>,
    { route },
  )
}

describe('Transactions', () => {
  it('renders mocked transactions and facets', async () => {
    renderTransactions('/transactions')

    expect(await screen.findByText('Corner Coffee')).toBeInTheDocument()
    expect(screen.getByText('City Apartments')).toBeInTheDocument()
    expect(screen.getByText('3 transactions')).toBeInTheDocument()
    const search = screen.getByRole('searchbox', { name: 'Search transactions' })
    expect(search).toHaveAttribute('type', 'search')
    expect(search).toHaveClass('no-native-search-clear')
    expect(screen.getByRole('table', { name: 'Transactions' })).toBeInTheDocument()
    expect(screen.getAllByRole('checkbox', { name: /select transaction/i }).length).toBeGreaterThan(
      0,
    )
  })

  it('keeps the transaction table on fixed non-overlapping columns', async () => {
    renderTransactions('/transactions')

    const table = await screen.findByRole('table', { name: 'Transactions' })

    expect(table).toHaveClass('table-fixed')
    expect(table).toHaveClass('min-w-[78rem]')
    expect(screen.getByRole('columnheader', { name: 'Bank / Type' })).toBeInTheDocument()
    expect(table.querySelector('colgroup col:nth-child(2)')).toHaveClass('w-40')
    expect(table.querySelector('colgroup col:nth-child(3)')).toHaveClass('w-60')
    expect(table.querySelector('colgroup col:nth-child(4)')).toHaveClass('w-28')
    expect(table.querySelector('colgroup col:nth-child(7)')).toHaveClass('w-48')
    expect(table.querySelector('colgroup col:nth-child(8)')).toHaveClass('w-52')
    expect(table.querySelector('thead th:last-child')).toHaveClass('sticky', 'right-0')
    expect(table.querySelector('thead th:first-child')).toHaveClass('px-0', 'text-center')
    expect(table.querySelector('tbody td:first-child')).toHaveClass('px-0', 'text-center')
  })

  it('round-trips search and source type/bank filter state through URL query params', async () => {
    const user = userEvent.setup()

    renderTransactions('/transactions')

    await user.type(screen.getByRole('searchbox', { name: 'Search transactions' }), 'coffee')

    await waitFor(() => {
      expect(screen.getByTestId('location').textContent).toContain('q=coffee')
    })

    await user.click(screen.getByRole('button', { name: 'Filters' }))
    fireEvent.change(screen.getByRole('textbox', { name: 'Filter by source type' }), {
      target: { value: 'Credit Card' },
    })
    fireEvent.change(screen.getByRole('textbox', { name: 'Filter by bank' }), {
      target: { value: 'HDFC' },
    })

    await waitFor(() => {
      expect(screen.getByTestId('location').textContent).toContain('q=coffee')
      expect(screen.getByTestId('location').textContent).toContain('source_type=Credit+Card')
      expect(screen.getByTestId('location').textContent).toContain('bank=HDFC')
    })
  })

  it('restores the initial URL state into the filter UI', async () => {
    renderTransactions('/transactions?q=rent&category=Housing')

    expect(await screen.findByDisplayValue('rent')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Filter by category' })).toHaveValue('Housing')
    expect(screen.getByText('City Apartments')).toBeInTheDocument()
  })

  it('paginates filtered search results and resets to page one when the search changes', async () => {
    const user = userEvent.setup()
    renderTransactions('/transactions?q=store&bank=HDFC')

    await user.click(screen.getByRole('button', { name: 'Next page' }))

    expect(screen.getByTestId('location')).toHaveTextContent('q=store&bank=HDFC&page=2')
    expect(screen.getByLabelText('Select transaction Store 21')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Next page' })).toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Previous page' }))

    expect(screen.getByLabelText('Select transaction Store 1')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous page' })).toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Next page' }))
    const search = screen.getByRole('searchbox', { name: 'Search transactions' })
    await user.clear(search)
    await user.type(search, 'coffee')

    await waitFor(() => {
      expect(screen.getByTestId('location')).toHaveTextContent('q=coffee&bank=HDFC&page=1')
    })
    expect(screen.getByLabelText('Select transaction Corner Coffee')).toBeInTheDocument()
  })

  it('highlights matching transaction text safely', async () => {
    renderTransactions('/transactions?q=coffee')

    const matches = await screen.findAllByText('Coffee', { selector: 'mark' })

    expect(matches).toHaveLength(2)
    matches.forEach((match) => expect(match).toHaveClass('bg-primary/20'))
  })

  it('shows selected transaction sum when rows are selected', async () => {
    const user = userEvent.setup()

    renderTransactions('/transactions')

    await user.click(await screen.findByLabelText(/select transaction corner coffee/i))

    expect(screen.getByText('1 selected')).toBeInTheDocument()
    expect(screen.getByText(/selected total/i)).toBeInTheDocument()
    expect(screen.queryByText(/total spend/i)).not.toBeInTheDocument()
  })

  it('selects contiguous transactions with shift-click', async () => {
    renderTransactions('/transactions')

    await screen.findByText('Corner Coffee')
    fireEvent.click(screen.getByLabelText(/select transaction corner coffee/i))
    fireEvent.click(screen.getByLabelText(/select transaction city apartments/i), {
      shiftKey: true,
    })

    expect(screen.getByText('3 selected')).toBeInTheDocument()
    expect(screen.getByLabelText(/select transaction corner coffee/i)).toBeChecked()
    expect(screen.getByLabelText(/select transaction neighborhood pharmacy/i)).toBeChecked()
    expect(screen.getByLabelText(/select transaction city apartments/i)).toBeChecked()
  })

  it('renders ignore tooltip through the document portal', async () => {
    const user = userEvent.setup()
    const { container } = renderTransactions('/transactions')

    const ignoreButtons = await screen.findAllByRole('button', {
      name: 'Ignore',
    })
    await user.hover(ignoreButtons[0])

    const tooltip = screen.getByText('Ignore')
    expect(tooltip).toBeInTheDocument()
    expect(tooltip.parentElement).toBe(document.body)
    expect(container).not.toContainElement(tooltip)
  })

  it('uses transaction ignore as the primary action in the ignore confirmation modal', async () => {
    const user = userEvent.setup()

    renderTransactions('/transactions')

    const ignoreButtons = await screen.findAllByRole('button', { name: 'Ignore' })
    await user.click(ignoreButtons[0])

    const heading = screen.getByRole('heading', { name: 'Ignore transaction' })
    const modalPanel = heading.parentElement!

    expect(heading).toBeInTheDocument()
    expect(
      screen.getByText('Ignored transactions are excluded from totals and dashboard charts.'),
    ).toBeInTheDocument()
    expect(screen.getByText('Merchant: Corner Coffee')).toBeInTheDocument()

    const ignoreThisTransaction = within(modalPanel).getByRole('button', {
      name: 'Ignore this transaction',
    })
    const ignoreMerchant = within(modalPanel).getByRole('button', { name: 'Ignore merchant' })
    expect(
      within(modalPanel)
        .getAllByRole('button')
        .map((button) => button.textContent),
    ).toEqual(['Ignore this transaction', 'Ignore merchant', 'Cancel'])
    expect(ignoreThisTransaction).toHaveClass('bg-primary')
    expect(ignoreMerchant).toHaveClass('border')
  })
})
