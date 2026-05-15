const colors: Record<string, string> = {
  crypto: 'bg-purple-100 text-purple-700',
  stock: 'bg-blue-100 text-blue-700',
  commodity: 'bg-yellow-100 text-yellow-700',
  currency: 'bg-green-100 text-green-700',
}

export default function Badge({ label }: { label: string }) {
  return (
    <span className={`inline-block rounded-full px-2 py-0.5 text-xs font-medium capitalize ${colors[label] ?? 'bg-gray-100 text-gray-600'}`}>
      {label}
    </span>
  )
}
