'use client'
import { useState, useEffect } from 'react'
import Header from '@/components/layout/Header'
import PageWrapper from '@/components/layout/PageWrapper'

interface Settings {
  showRequestButton: boolean
  refreshInterval: number
  darkMode: boolean
}

const DEFAULT_SETTINGS: Settings = {
  showRequestButton: false,
  refreshInterval: 30,
  darkMode: false,
}

export default function SettingsPage() {
  const [settings, setSettings] = useState<Settings>(DEFAULT_SETTINGS)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    const savedSettings = localStorage.getItem('app_settings')
    if (savedSettings) {
      try {
        setSettings(JSON.parse(savedSettings))
      } catch (error) {
        console.error('Failed to parse settings:', error)
      }
    }
  }, [])

  const handleSave = () => {
    localStorage.setItem('app_settings', JSON.stringify(settings))
    setSaved(true)
    setTimeout(() => setSaved(false), 3000)
  }

  const handleReset = () => {
    if (window.confirm('Are you sure you want to reset all settings to default?')) {
      setSettings(DEFAULT_SETTINGS)
      localStorage.removeItem('app_settings')
      setSaved(true)
      setTimeout(() => setSaved(false), 3000)
    }
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />
      <PageWrapper>
        <div className="mx-auto max-w-2xl">
          <div className="mb-6">
            <h1 className="text-3xl font-bold text-gray-800">Settings</h1>
            <p className="mt-2 text-gray-600">
              Customize your Financial Market Price Aggregator experience
            </p>
          </div>

          {saved && (
            <div className="mb-4 rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-green-700 fade-in">
              ✅ Settings saved successfully!
            </div>
          )}

          <div className="card space-y-6">
            <div className="flex items-start justify-between border-b pb-6">
              <div className="flex-1">
                <h3 className="font-semibold text-gray-800">Show Request Asset Button</h3>
                <p className="mt-1 text-sm text-gray-600">
                  Display the "Request New Asset" button in the asset modal
                </p>
              </div>
              <label className="relative inline-flex cursor-pointer items-center">
                <input
                  type="checkbox"
                  checked={settings.showRequestButton}
                  onChange={(e) =>
                    setSettings({ ...settings, showRequestButton: e.target.checked })
                  }
                  className="peer sr-only"
                />
                <div className="peer h-6 w-11 rounded-full bg-gray-200 after:absolute after:left-[2px] after:top-[2px] after:h-5 after:w-5 after:rounded-full after:border after:border-gray-300 after:bg-white after:transition-all after:content-[''] peer-checked:bg-blue-600 peer-checked:after:translate-x-full peer-checked:after:border-white peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300"></div>
              </label>
            </div>

            <div className="border-b pb-6">
              <h3 className="font-semibold text-gray-800">Auto-refresh Interval</h3>
              <p className="mt-1 text-sm text-gray-600">
                How often should prices be automatically refreshed?
              </p>
              <div className="mt-4 flex gap-2">
                {[15, 30, 60, 120].map((interval) => (
                  <button
                    key={interval}
                    onClick={() => setSettings({ ...settings, refreshInterval: interval })}
                    className={`rounded-lg px-4 py-2 text-sm font-medium transition ${
                      settings.refreshInterval === interval
                        ? 'bg-blue-600 text-white'
                        : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                    }`}
                  >
                    {interval < 60 ? `${interval}s` : `${interval / 60}m`}
                  </button>
                ))}
              </div>
            </div>

            <div className="flex items-start justify-between pb-6">
              <div className="flex-1">
                <h3 className="font-semibold text-gray-800">Dark Mode</h3>
                <p className="mt-1 text-sm text-gray-600">
                  Enable dark theme for better viewing in low light
                  <span className="ml-2 rounded bg-yellow-100 px-2 py-0.5 text-xs text-yellow-700">
                    Coming Soon
                  </span>
                </p>
              </div>
              <label className="relative inline-flex cursor-not-allowed items-center opacity-50">
                <input
                  type="checkbox"
                  checked={settings.darkMode}
                  disabled
                  className="peer sr-only"
                />
                <div className="peer h-6 w-11 rounded-full bg-gray-200 after:absolute after:left-[2px] after:top-[2px] after:h-5 after:w-5 after:rounded-full after:border after:border-gray-300 after:bg-white after:transition-all after:content-['']"></div>
              </label>
            </div>

            <div className="flex gap-3 pt-2">
              <button
                onClick={handleSave}
                className="flex-1 rounded-lg bg-blue-600 px-4 py-2.5 font-medium text-white transition hover:bg-blue-700 hover:shadow-md"
              >
                💾 Save Settings
              </button>
              <button
                onClick={handleReset}
                className="rounded-lg border border-gray-300 bg-white px-4 py-2.5 font-medium text-gray-700 transition hover:bg-gray-50"
              >
                🔄 Reset
              </button>
            </div>
          </div>

          <div className="mt-6 rounded-lg bg-blue-50 border border-blue-200 p-4">
            <div className="flex gap-3">
              <span className="text-2xl">💡</span>
              <div>
                <h4 className="font-semibold text-blue-900">Settings are saved locally</h4>
                <p className="mt-1 text-sm text-blue-700">
                  Your preferences are stored in your browser's local storage and will persist
                  across sessions.
                </p>
              </div>
            </div>
          </div>
        </div>
      </PageWrapper>
    </div>
  )
}
