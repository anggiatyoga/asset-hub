import type { Asset } from '@/types'
import Badge from './ui/Badge'
import PriceChange from './PriceChange'

interface AssetTableProps {
  assets: Asset[]
  onRemove: (assetId: string) => void
  isLoading?: boolean
}

function relativeTime(dateStr: string): string {
  const diff = Math.floor((Date.now() - new Date(dateStr).getTime()) / 1000)
  if (diff < 60) return `${diff} dtk lalu`
  if (diff < 3600) return `${Math.floor(diff / 60)} mnt lalu`
  if (diff < 86400) return `${Math.floor(diff / 3600)} jam lalu`
  return `${Math.floor(diff / 86400)} hari lalu`
}

function formatPrice(price: number): string {
  return price.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function SkeletonRow() {
  return (
    <tr className="animate-pulse">
      {Array.from({ length: 7 }).map((_, i) => (
        <td key={i} className="px-4 py-3">
          <div className="h-4 rounded bg-gray-200" />
        </td>
      ))}
    </tr>
  )
}

export default function AssetTable({ assets, onRemove, isLoading }: AssetTableProps) {
  if (isLoading) {
    return (
      <div className="overflow-hidden rounded-xl border bg-white shadow-sm">
        <table className="w-full text-sm">
          <thead className="bg-gray-50 text-left text-xs font-semibold uppercase text-gray-500">
            <tr>
              {['Symbol', 'Nama', 'Kategori', 'Harga', '24h', 'Update', 'Aksi'].map((h) => (
                <th key={h} className="px-4 py-3">{h}</th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y">
            {Array.from({ length: 4 }).map((_, i) => <SkeletonRow key={i} />)}
          </tbody>
        </table>
      </div>
    )
  }

  if (assets.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center rounded-xl border bg-white py-16 text-center shadow-sm">
        <span className="text-4xl">🔍</span>
        <p className="mt-3 font-medium text-gray-700">Watchlist Anda masih kosong.</p>
        <p className="text-sm text-gray-500">Klik &quot;+ Add Asset&quot; untuk mulai memantau aset.</p>
      </div>
    )
  }

  return (
    <>
      {/* Desktop Table */}
      <div className="hidden overflow-hidden rounded-xl border bg-white shadow-sm md:block">
        <table className="w-full text-sm">
          <thead className="bg-gray-50 text-left text-xs font-semibold uppercase text-gray-500">
            <tr>
              {['Symbol', 'Nama', 'Kategori', 'Harga (USD)', '24h Change', 'Last Update', 'Aksi'].map((h) => (
                <th key={h} className="px-4 py-3">{h}</th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y">
            {assets.map((asset) => (
              <tr key={asset.id} className="hover:bg-gray-50">
                <td className="px-4 py-3 font-semibold text-gray-800">{asset.symbol}</td>
                <td className="px-4 py-3 text-gray-600">{asset.name}</td>
                <td className="px-4 py-3"><Badge label={asset.category} /></td>
                <td className="px-4 py-3 font-medium">${formatPrice(asset.price)}</td>
                <td className="px-4 py-3"><PriceChange value={asset.change_24h} /></td>
                <td className="px-4 py-3 text-gray-400 text-xs">{relativeTime(asset.last_update)}</td>
                <td className="px-4 py-3">
                  <button
                    onClick={() => onRemove(asset.id)}
                    className="text-red-400 hover:text-red-600"
                    title="Hapus dari watchlist"
                  >
                    🗑️
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Mobile Cards */}
      <div className="grid gap-3 md:hidden">
        {assets.map((asset) => (
          <div key={asset.id} className="rounded-xl border bg-white p-4 shadow-sm">
            <div className="flex items-start justify-between">
              <div>
                <div className="flex items-center gap-2">
                  <span className="font-bold text-gray-800">{asset.symbol}</span>
                  <Badge label={asset.category} />
                </div>
                <p className="text-sm text-gray-500">{asset.name}</p>
              </div>
              <button onClick={() => onRemove(asset.id)} className="text-red-400 hover:text-red-600">🗑️</button>
            </div>
            <div className="mt-3 flex items-center gap-4">
              <span className="text-xl font-semibold">${formatPrice(asset.price)}</span>
              <PriceChange value={asset.change_24h} />
            </div>
          </div>
        ))}
      </div>
    </>
  )
}
