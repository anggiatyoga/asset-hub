export default function PriceChange({ value }: { value: number }) {
  const isPositive = value >= 0
  return (
    <span className={`inline-flex items-center gap-0.5 font-medium ${isPositive ? 'text-green-600' : 'text-red-500'}`}>
      {isPositive ? '▲' : '▼'} {isPositive ? '+' : ''}{value.toFixed(2)}%
    </span>
  )
}
