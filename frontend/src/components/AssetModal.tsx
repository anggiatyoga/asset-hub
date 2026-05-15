'use client'
import { useState, useEffect } from 'react'
import type { Asset } from '@/types'
import { getAssets } from '@/services/assets'
import Modal from './ui/Modal'
import Badge from './ui/Badge'
import Spinner from './ui/Spinner'

interface AssetModalProps {
  isOpen: boolean
  onClose: () => void
  onAdd: (assetId: string) => void
  watchlistIds: string[]
}

const CATEGORIES = ['Semua', 'crypto', 'stock', 'commodity', 'currency']

export default function AssetModal({ isOpen, onClose, onAdd, watchlistIds }: AssetModalProps) {
  const [assets, setAssets] = useState<Asset[]>([])
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('Semua')
  const [adding, setAdding] = useState<string | null>(null)

  useEffect(() => {
    if (!isOpen) return
    setLoading(true)
    getAssets({ limit: 40 })
      .then(setAssets)
      .finally(() => setLoading(false))
  }, [isOpen])

  const filtered = assets.filter((a) => {
    const matchSearch = a.name.toLowerCase().includes(search.toLowerCase()) ||
      a.symbol.toLowerCase().includes(search.toLowerCase())
    const matchCat = category === 'Semua' || a.category === category
    return matchSearch && matchCat
  })

  const handleAdd = async (assetId: string) => {
    setAdding(assetId)
    try {
      await onAdd(assetId)
    } finally {
      setAdding(null)
    }
  }

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Tambah Aset ke Watchlist">
      <div className="space-y-3">
        <input
          type="text"
          placeholder="🔍 Cari nama atau simbol..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="w-full rounded-lg border px-3 py-2 text-sm outline-none focus:border-blue-400 focus:ring-1 focus:ring-blue-400"
        />
        <div className="flex flex-wrap gap-2">
          {CATEGORIES.map((cat) => (
            <button
              key={cat}
              onClick={() => setCategory(cat)}
              className={`rounded-full px-3 py-1 text-xs font-medium capitalize transition ${
                category === cat
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
              }`}
            >
              {cat}
            </button>
          ))}
        </div>

        <div className="max-h-72 overflow-y-auto divide-y rounded-lg border">
          {loading ? (
            <div className="flex justify-center py-8"><Spinner /></div>
          ) : filtered.length === 0 ? (
            <p className="py-6 text-center text-sm text-gray-500">Tidak ada aset ditemukan</p>
          ) : (
            filtered.map((asset) => {
              const inWatchlist = watchlistIds.includes(asset.id)
              return (
                <div key={asset.id} className="flex items-center justify-between px-3 py-2.5 hover:bg-gray-50">
                  <div className="flex items-center gap-3">
                    <div>
                      <div className="flex items-center gap-1.5">
                        <span className="font-semibold text-sm text-gray-800">{asset.symbol}</span>
                        <Badge label={asset.category} />
                      </div>
                      <p className="text-xs text-gray-500">{asset.name}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-3">
                    <span className="text-sm font-medium text-gray-700">
                      ${asset.price.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                    </span>
                    <button
                      onClick={() => !inWatchlist && handleAdd(asset.id)}
                      disabled={inWatchlist || adding === asset.id}
                      className={`rounded-lg px-3 py-1 text-xs font-medium transition ${
                        inWatchlist
                          ? 'bg-gray-100 text-gray-400 cursor-not-allowed'
                          : 'bg-blue-600 text-white hover:bg-blue-700'
                      }`}
                    >
                      {adding === asset.id ? '...' : inWatchlist ? 'Added' : '+ Add'}
                    </button>
                  </div>
                </div>
              )
            })
          )}
        </div>

        <button
          disabled
          className="w-full rounded-lg border border-dashed border-gray-300 py-2 text-sm text-gray-400 cursor-not-allowed"
        >
          📋 Request Aset Baru (Coming Soon)
        </button>
      </div>
    </Modal>
  )
}
