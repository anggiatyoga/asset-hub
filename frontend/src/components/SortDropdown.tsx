interface SortDropdownProps {
  selectedSort: string
  onSortChange: (sort: string) => void
}

const SORT_OPTIONS = [
  { value: 'none', label: 'Default Order' },
  { value: 'price_asc', label: 'Price: Low to High' },
  { value: 'price_desc', label: 'Price: High to Low' },
  { value: 'change_asc', label: 'Change: Low to High' },
  { value: 'change_desc', label: 'Change: High to Low' },
  { value: 'top_gainer', label: 'Top Gainers' },
]

export default function SortDropdown({ selectedSort, onSortChange }: SortDropdownProps) {
  return (
    <div className="flex items-center gap-2">
      <label htmlFor="sort" className="text-sm font-medium text-gray-600">
        Sort by:
      </label>
      <select
        id="sort"
        value={selectedSort}
        onChange={(e) => onSortChange(e.target.value)}
        className="rounded-lg border border-gray-200 bg-white px-3 py-2 text-sm font-medium text-gray-700 outline-none transition hover:border-gray-300 focus:border-blue-400 focus:ring-2 focus:ring-blue-100"
      >
        {SORT_OPTIONS.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </div>
  )
}
