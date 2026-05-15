'use client'
import { useEffect, useState, useCallback } from 'react'
import Header from '@/components/layout/Header'
import PageWrapper from '@/components/layout/PageWrapper'
import AssetTable from '@/components/AssetTable'
import AssetModal from '@/components/AssetModal'
import FilterBar from '@/components/FilterBar'
import SortDropdown from '@/components/SortDropdown'
import LoadingSpinner from '@/components/LoadingSpinner'
import ErrorMessage from '@/components/ErrorMessage'
import { useWatchlist } from '@/hooks/useWatchlist'

export default function DashboardPage() {
  const { watchlist, loading, error, fetchWatchlist, add, remove } = useWatchlist()
  const [modalOpen, setModalOpen] = useState(false)
  const [category, setCategory] = useState('all')
  const [sortBy, setSortBy] = useState('none')
  const [lastUpdate, setLastUpdate] = useState(new Date())
  const [isRefreshing, setIsRefreshing] = useState(false)

  // Fetch watchlist on mount and set up auto-refresh
  useEffect(() => {
    fetchWatchlist()
    setLastUpdate(new Date())
  }, [fetchWatchlist])

  // Auto-refresh every 30 seconds
  useEffect(() => {
    const interval = setInterval(() => {
      handleRefresh()
    }, 30000) // 30 seconds

    return () => clearInterval(interval)
  }, [fetchWatchlist])

  const handleRefresh = useCallback(async () => {
    setIsRefreshing(true)
    await fetchWatchlist()
    setLastUpdate(new Date())
    setIsRefreshing(false)
  }, [fetchWatchlist])

  const handleAdd = async (assetId: string) => {
    await add(assetId)
    setModalOpen(false)
  }

  const handleRemove = async (assetId: string) => {
    const asset = watchlist.find(a => a.id === assetId)
    if (!asset) return

    const confirmed = window.confirm(
      `Are you sure you want to remove ${asset.name} (${asset.symbol}) from your watchlist?`
    )
    
    if (confirmed) {
      await remove(assetId)
    }
  }

  // Filter and sort watchlist
  const filteredAndSorted = watchlist
    .filter((asset) => {
      if (category === 'all') return true
      return asset.category === category
    })
    .sort((a, b) => {
      switch (sortBy) {
        case 'price_asc':
          return a.price - b.price
        case 'price_desc':
          return b.price - a.price
        case 'change_asc':
          return a.change_24h - b.change_24h
        case 'change_desc':
          return b.change_24h - a.change_24h
        case 'top_gainer':
          return b.change_24h - a.change_24h
        default:
          return 0
      }
    })

  const watchlistIds = watchlist.map((a) => a.id)

  // Format relative time
  const formatRelativeTime = (date: Date) => {
    const seconds = Math.floor((Date.now() - date.getTime()) / 1000)
    if (seconds < 10) return 'just now'
    if (seconds < 60) return `${seconds} seconds ago`
    if (seconds < 3600) return `${Math.floor(seconds / 60)} minutes ago`
    return `${Math.floor(seconds / 3600)} hours ago`
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />
      <PageWrapper>
        {/* Header Section */}
        <div className="mb-6">
          <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div>
              <h2 className="text-2xl font-bold text-gray-800">
                My Watchlist{' '}
                <span className="ml-2 rounded-full bg-blue-100 px-3 py-1 text-sm font-medium text-blue-700">
                  {filteredAndSorted.length}
                </span>
              </h2>
              <p className="mt-1 text-sm text-gray-500">
                Last updated: {formatRelativeTime(lastUpdate)}
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              <button
                onClick={handleRefresh}
                disabled={loading || isRefreshing}
                className="flex items-center gap-2 rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-600 transition hover:bg-gray-50 disabled:opacity-50"
              >
                <span className={isRefreshing ? 'animate-spin' : ''}>🔄</span>
                {isRefreshing ? 'Refreshing...' : 'Refresh'}
              </button>
              <button
                onClick={() => setModalOpen(true)}
                className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-blue-700 hover:shadow-md"
              >
                <span>+</span>
                Add Asset
              </button>
            </div>
          </div>
        </div>

        {/* Filter & Sort Section */}
        <div className="mb-6 flex flex-col gap-4 rounded-xl bg-white p-4 shadow-sm md:flex-row md:items-center md:justify-between">
          <FilterBar selectedCategory={category} onCategoryChange={setCategory} />
          <SortDropdown selectedSort={sortBy} onSortChange={setSortBy} />
        </div>

        {/* Error Message */}
        {error && (
          <div className="mb-4">
            <ErrorMessage message={error} onRetry={handleRefresh} type="error" />
          </div>
        )}

        {/* Loading State */}
        {loading && watchlist.length === 0 ? (
          <div className="flex min-h-[400px] items-center justify-center rounded-xl bg-white shadow-sm">
            <LoadingSpinner size="lg" text="Loading your watchlist..." />
          </div>
        ) : (
          /* Asset Table */
          <AssetTable 
            assets={filteredAndSorted} 
            onRemove={handleRemove} 
            isLoading={false} 
          />
        )}

        {/* Add Asset Modal */}
        <AssetModal
          isOpen={modalOpen}
          onClose={() => setModalOpen(false)}
          onAdd={handleAdd}
          watchlistIds={watchlistIds}
        />
      </PageWrapper>
    </div>
  )
}
