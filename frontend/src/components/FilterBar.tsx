interface FilterBarProps {
  selectedCategory: string
  onCategoryChange: (category: string) => void
}

const CATEGORIES = [
  { value: 'all', label: 'All Assets', icon: '📊' },
  { value: 'crypto', label: 'Crypto', icon: '₿' },
  { value: 'stock', label: 'Stocks', icon: '📈' },
  { value: 'commodity', label: 'Commodities', icon: '🥇' },
  { value: 'currency', label: 'Currencies', icon: '💱' },
]

export default function FilterBar({ selectedCategory, onCategoryChange }: FilterBarProps) {
  return (
    <div className="flex flex-wrap gap-2">
      {CATEGORIES.map((cat) => (
        <button
          key={cat.value}
          onClick={() => onCategoryChange(cat.value)}
          className={`flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-medium transition-all ${
            selectedCategory === cat.value
              ? 'bg-blue-600 text-white shadow-md'
              : 'bg-white text-gray-600 hover:bg-gray-50 border border-gray-200'
          }`}
        >
          <span>{cat.icon}</span>
          <span>{cat.label}</span>
        </button>
      ))}
    </div>
  )
}
