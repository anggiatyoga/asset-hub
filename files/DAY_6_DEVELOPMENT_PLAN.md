# Day 6: Frontend Polish & Integration Testing - Development Plan

**Project**: Financial Market Price Aggregator (FMPA)  
**Phase**: Frontend Polish & Integration Testing  
**Duration**: 5-7 hours  
**Date**: Day 6 of 7  
**Status**: Ready to Start

---

## Overview

Day 6 fokus pada penyempurnaan UI/UX frontend dan pengujian integrasi end-to-end. Semua fitur inti sudah diimplementasikan di Day 5, sekarang kita akan memastikan aplikasi berjalan lancar, responsif, dan user-friendly.

---

## Prerequisites

Sebelum memulai Day 6, pastikan sudah selesai:

- ✅ Backend API berjalan di port 3001
- ✅ Frontend Next.js berjalan di port 3000
- ✅ Authentication (login/logout) berfungsi
- ✅ Dashboard menampilkan watchlist
- ✅ Dapat menambah asset ke watchlist
- ✅ Asset list component sudah ada
- ✅ Add Asset Modal sudah berfungsi

---

## Morning Session (3-4 hours)

### 6.1 Filter & Sort Features

**Objective**: Implementasi filtering dan sorting untuk asset list

**Tasks**:

1. **Create FilterBar Component** (`components/FilterBar.tsx`)
   ```typescript
   interface FilterBarProps {
     selectedCategory: string;
     onCategoryChange: (category: string) => void;
   }
   
   Categories: ["All", "Crypto", "Stock", "Commodity", "Currency"]
   ```

2. **Create SortDropdown Component** (`components/SortDropdown.tsx`)
   ```typescript
   interface SortDropdownProps {
     selectedSort: string;
     onSortChange: (sort: string) => void;
   }
   
   Sort Options:
   - "none" → Default order
   - "price_asc" → Price: Low to High
   - "price_desc" → Price: High to Low
   - "change_asc" → Change: Low to High
   - "change_desc" → Change: High to Low
   - "top_gainer" → Top Gainers First
   ```

3. **Update Dashboard Page**
   - Add FilterBar above asset list
   - Add SortDropdown next to FilterBar
   - Update API call: `GET /api/assets?category=${category}&sort_by=${sortBy}`
   - Re-fetch data when filter/sort changes

4. **Update AssetModal Component**
   - Add category filter inside modal
   - Add search input for filtering by name/symbol
   - Filter assets client-side based on search term

**Implementation Steps**:

```typescript
// app/dashboard/page.tsx
const [category, setCategory] = useState("all");
const [sortBy, setSortBy] = useState("none");
const [assets, setAssets] = useState([]);

useEffect(() => {
  const params = new URLSearchParams();
  if (category !== "all") params.append("category", category);
  if (sortBy !== "none") params.append("sort_by", sortBy);
  
  fetch(`${API_URL}/api/assets?${params.toString()}`)
    .then(res => res.json())
    .then(data => setAssets(data.data));
}, [category, sortBy]);
```

**Testing**:
- [ ] Filter by Crypto → only crypto assets shown
- [ ] Filter by Stock → only stock assets shown
- [ ] Sort by Top Gainer → highest % change first
- [ ] Sort by Price Desc → highest price first
- [ ] Combine filter + sort → works correctly
- [ ] Reset filters → shows all assets

**Time Estimate**: 45-60 minutes

**Acceptance Criteria**:
- ✅ Filter dropdown shows 5 categories
- ✅ Sort dropdown shows 6 options
- ✅ Filtering updates asset list correctly
- ✅ Sorting updates asset list correctly
- ✅ Filter + Sort work together
- ✅ UI updates without page reload

---

### 6.2 Responsive Design

**Objective**: Pastikan aplikasi mobile-friendly dan responsive

**Tasks**:

1. **Define Breakpoints** (in `tailwind.config.js` or CSS)
   ```css
   /* Mobile: 320px - 767px */
   /* Tablet: 768px - 1023px */
   /* Desktop: 1024px+ */
   ```

2. **Update Navigation Component**
   - Mobile: Hamburger menu
   - Desktop: Horizontal nav bar
   - Logo responsive size
   - User menu dropdown

3. **Update Dashboard Layout**
   - Mobile: Single column, stacked layout
   - Tablet: 2-column grid for asset cards
   - Desktop: 3-column grid or table view

4. **Update AssetList Component**
   - Mobile: Card view (vertical stack)
   - Desktop: Table view (horizontal rows)
   - Touch-friendly buttons (min 44px height)

5. **Update AssetModal**
   - Mobile: Full-screen modal
   - Desktop: Centered modal with max-width

6. **Update FilterBar & SortDropdown**
   - Mobile: Stack vertically
   - Desktop: Inline horizontal

**Implementation Steps**:

```typescript
// components/AssetList.tsx
<div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
  {assets.map(asset => (
    <AssetCard key={asset.id} asset={asset} />
  ))}
</div>

// components/Navigation.tsx
<nav className="flex flex-col md:flex-row items-center justify-between p-4">
  <div className="logo mb-4 md:mb-0">FMPA</div>
  <div className="menu hidden md:flex space-x-4">
    <a href="/dashboard">Dashboard</a>
    <a href="/settings">Settings</a>
  </div>
  <button className="md:hidden">☰</button>
</nav>
```

**Testing**:
- [ ] Test on Chrome DevTools (320px, 768px, 1024px)
- [ ] Test on actual iPhone (Safari)
- [ ] Test on actual Android (Chrome)
- [ ] Test on iPad (Safari)
- [ ] Navigation works on mobile
- [ ] Buttons are touch-friendly (not too small)
- [ ] Text is readable (not too small)
- [ ] No horizontal scroll on mobile

**Time Estimate**: 45-60 minutes

**Acceptance Criteria**:
- ✅ App works on 320px width (iPhone SE)
- ✅ App works on 768px width (iPad)
- ✅ App works on 1024px+ width (Desktop)
- ✅ Navigation responsive
- ✅ Asset cards/table responsive
- ✅ Modal responsive
- ✅ Buttons min 44px height on mobile

---

### 6.3 Error Handling & Loading States

**Objective**: Graceful error handling dan loading indicators

**Tasks**:

1. **Create LoadingSpinner Component** (`components/LoadingSpinner.tsx`)
   ```typescript
   export default function LoadingSpinner({ size = "md" }) {
     return (
       <div className="flex justify-center items-center">
         <div className="animate-spin rounded-full border-4 border-blue-500 border-t-transparent h-12 w-12" />
       </div>
     );
   }
   ```

2. **Create ErrorMessage Component** (`components/ErrorMessage.tsx`)
   ```typescript
   interface ErrorMessageProps {
     message: string;
     onRetry?: () => void;
   }
   
   export default function ErrorMessage({ message, onRetry }) {
     return (
       <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
         <p>{message}</p>
         {onRetry && <button onClick={onRetry}>Retry</button>}
       </div>
     );
   }
   ```

3. **Update Dashboard Page**
   - Add loading state: `const [loading, setLoading] = useState(true)`
   - Add error state: `const [error, setError] = useState(null)`
   - Show LoadingSpinner while fetching
   - Show ErrorMessage if fetch fails
   - Add retry button

4. **Update API Client** (`services/api.ts`)
   - Add error interceptor
   - Handle 401 → auto logout + redirect to login
   - Handle 500 → show error message
   - Handle network error → show "Connection failed"

5. **Update All API Calls**
   - Wrap in try-catch
   - Set loading state before fetch
   - Set error state on catch
   - Clear loading state after fetch

**Implementation Steps**:

```typescript
// app/dashboard/page.tsx
const [loading, setLoading] = useState(true);
const [error, setError] = useState(null);

const fetchAssets = async () => {
  try {
    setLoading(true);
    setError(null);
    const response = await fetch(`${API_URL}/api/assets`);
    if (!response.ok) throw new Error("Failed to fetch assets");
    const data = await response.json();
    setAssets(data.data);
  } catch (err) {
    setError(err.message);
  } finally {
    setLoading(false);
  }
};

// Render
if (loading) return <LoadingSpinner />;
if (error) return <ErrorMessage message={error} onRetry={fetchAssets} />;
return <AssetList assets={assets} />;
```

**Testing**:
- [ ] Stop backend → see error message
- [ ] Click retry → re-fetch data
- [ ] Slow network → see loading spinner
- [ ] Invalid token → redirect to login
- [ ] API returns 500 → show error message
- [ ] Network offline → show connection error

**Time Estimate**: 30-45 minutes

**Acceptance Criteria**:
- ✅ Loading spinner shows while fetching
- ✅ Error message shows on failure
- ✅ Retry button works
- ✅ 401 errors redirect to login
- ✅ App doesn't crash on errors
- ✅ User-friendly error messages (no technical jargon)

---

### 6.4 Price Updates (Auto-refresh)

**Objective**: Auto-refresh prices setiap 30 detik

**Tasks**:

1. **Add Auto-refresh Logic to Dashboard**
   ```typescript
   useEffect(() => {
     const interval = setInterval(() => {
       fetchAssets(); // Re-fetch prices
     }, 30000); // 30 seconds
     
     return () => clearInterval(interval);
   }, []);
   ```

2. **Add Last Update Timestamp**
   - Display "Last updated: 2 minutes ago"
   - Update timestamp on each refresh
   - Use relative time (e.g., "just now", "1 min ago")

3. **Add Refresh Button**
   - Manual refresh button in header
   - Show loading indicator during refresh
   - Disable button while refreshing

4. **Add Refresh Indicator**
   - Small icon/text showing "Updating..."
   - Fade in/out animation
   - Don't disrupt user experience

**Implementation Steps**:

```typescript
// app/dashboard/page.tsx
const [lastUpdate, setLastUpdate] = useState(new Date());
const [isRefreshing, setIsRefreshing] = useState(false);

const fetchAssets = async () => {
  setIsRefreshing(true);
  try {
    const response = await fetch(`${API_URL}/api/assets`);
    const data = await response.json();
    setAssets(data.data);
    setLastUpdate(new Date());
  } catch (err) {
    console.error(err);
  } finally {
    setIsRefreshing(false);
  }
};

useEffect(() => {
  fetchAssets(); // Initial fetch
  const interval = setInterval(fetchAssets, 30000);
  return () => clearInterval(interval);
}, []);

// Render
<div className="flex items-center justify-between">
  <span className="text-sm text-gray-500">
    Last updated: {formatRelativeTime(lastUpdate)}
  </span>
  <button onClick={fetchAssets} disabled={isRefreshing}>
    {isRefreshing ? "Refreshing..." : "Refresh"}
  </button>
</div>
```

**Testing**:
- [ ] Prices update automatically after 30 seconds
- [ ] Last update timestamp updates
- [ ] Manual refresh button works
- [ ] Refresh indicator shows during update
- [ ] Auto-refresh doesn't interrupt user interaction
- [ ] Interval clears on component unmount

**Time Estimate**: 30-45 minutes

**Acceptance Criteria**:
- ✅ Auto-refresh every 30 seconds
- ✅ Last update timestamp displayed
- ✅ Manual refresh button works
- ✅ Loading indicator during refresh
- ✅ Doesn't disrupt user experience
- ✅ Interval clears properly

---

## Afternoon Session (2-3 hours)

### 6.5 Remove from Watchlist

**Objective**: Implementasi fitur hapus asset dari watchlist

**Tasks**:

1. **Add Delete Button to AssetCard**
   ```typescript
   <button 
     onClick={() => onRemove(asset.id)}
     className="text-red-500 hover:text-red-700"
   >
     Remove
   </button>
   ```

2. **Add Confirmation Dialog**
   - Show confirmation before delete
   - "Are you sure you want to remove {asset.name}?"
   - Cancel / Confirm buttons

3. **Implement Delete API Call**
   ```typescript
   const removeFromWatchlist = async (assetId: string) => {
     const confirmed = window.confirm("Remove this asset?");
     if (!confirmed) return;
     
     try {
       await fetch(`${API_URL}/api/watchlist/${assetId}`, {
         method: "DELETE",
         headers: { Authorization: `Bearer ${token}` }
       });
       
       // Remove from UI
       setWatchlist(prev => prev.filter(item => item.asset_id !== assetId));
     } catch (err) {
       alert("Failed to remove asset");
     }
   };
   ```

4. **Update UI After Delete**
   - Remove asset from watchlist state
   - Show success message (toast/notification)
   - Update asset count

**Testing**:
- [ ] Click remove button → confirmation shows
- [ ] Click cancel → asset not removed
- [ ] Click confirm → asset removed from UI
- [ ] API call succeeds → asset removed from DB
- [ ] API call fails → error message shown
- [ ] Refresh page → asset still removed

**Time Estimate**: 20-30 minutes

**Acceptance Criteria**:
- ✅ Delete button visible on each watchlist item
- ✅ Confirmation dialog shows before delete
- ✅ DELETE API call succeeds
- ✅ Asset removed from UI immediately
- ✅ Error handling if delete fails
- ✅ Success message shown

---

### 6.6 Settings/Config Page (Optional)

**Objective**: Halaman settings untuk konfigurasi aplikasi

**Tasks**:

1. **Create Settings Page** (`app/settings/page.tsx`)
   ```typescript
   export default function SettingsPage() {
     const [showRequestButton, setShowRequestButton] = useState(false);
     const [refreshInterval, setRefreshInterval] = useState(30);
     const [darkMode, setDarkMode] = useState(false);
     
     return (
       <div className="settings-page">
         <h1>Settings</h1>
         
         <div className="setting-item">
           <label>Show Request Asset Button</label>
           <input 
             type="checkbox" 
             checked={showRequestButton}
             onChange={(e) => setShowRequestButton(e.target.checked)}
           />
         </div>
         
         <div className="setting-item">
           <label>Auto-refresh Interval (seconds)</label>
           <select value={refreshInterval} onChange={(e) => setRefreshInterval(e.target.value)}>
             <option value={15}>15 seconds</option>
             <option value={30}>30 seconds</option>
             <option value={60}>1 minute</option>
           </select>
         </div>
         
         <div className="setting-item">
           <label>Dark Mode</label>
           <input 
             type="checkbox" 
             checked={darkMode}
             onChange={(e) => setDarkMode(e.target.checked)}
           />
         </div>
         
         <button onClick={saveSettings}>Save Settings</button>
       </div>
     );
   }
   ```

2. **Save Settings to localStorage**
   ```typescript
   const saveSettings = () => {
     localStorage.setItem("settings", JSON.stringify({
       showRequestButton,
       refreshInterval,
       darkMode
     }));
   };
   ```

3. **Load Settings on App Start**
   ```typescript
   useEffect(() => {
     const saved = localStorage.getItem("settings");
     if (saved) {
       const settings = JSON.parse(saved);
       setShowRequestButton(settings.showRequestButton);
       setRefreshInterval(settings.refreshInterval);
       setDarkMode(settings.darkMode);
     }
   }, []);
   ```

4. **Apply Settings**
   - Hide/show request button based on setting
   - Update refresh interval dynamically
   - Apply dark mode theme

**Testing**:
- [ ] Toggle settings → saved to localStorage
- [ ] Refresh page → settings persist
- [ ] Change refresh interval → auto-refresh updates
- [ ] Toggle dark mode → theme changes
- [ ] Toggle request button → button shows/hides

**Time Estimate**: 30-45 minutes

**Acceptance Criteria**:
- ✅ Settings page accessible
- ✅ Settings saved to localStorage
- ✅ Settings persist after refresh
- ✅ Settings applied to app
- ✅ UI updates when settings change

---

### 6.7 CSS/Styling Improvements

**Objective**: Polish UI untuk tampilan profesional

**Tasks**:

1. **Define Color Scheme**
   ```css
   :root {
     --primary: #3B82F6;      /* Blue */
     --secondary: #10B981;    /* Green */
     --danger: #EF4444;       /* Red */
     --warning: #F59E0B;      /* Orange */
     --background: #F9FAFB;   /* Light Gray */
     --text: #111827;         /* Dark Gray */
     --border: #E5E7EB;       /* Border Gray */
   }
   ```

2. **Update Typography**
   ```css
   body {
     font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif;
     font-size: 16px;
     line-height: 1.5;
     color: var(--text);
   }
   
   h1 { font-size: 2rem; font-weight: 700; }
   h2 { font-size: 1.5rem; font-weight: 600; }
   h3 { font-size: 1.25rem; font-weight: 600; }
   ```

3. **Consistent Spacing**
   ```css
   .container { padding: 1rem; }
   .section { margin-bottom: 2rem; }
   .card { padding: 1.5rem; margin-bottom: 1rem; }
   ```

4. **Add Component Animations**
   ```css
   .fade-in {
     animation: fadeIn 0.3s ease-in;
   }
   
   @keyframes fadeIn {
     from { opacity: 0; transform: translateY(10px); }
     to { opacity: 1; transform: translateY(0); }
   }
   
   .button {
     transition: all 0.2s ease;
   }
   
   .button:hover {
     transform: translateY(-2px);
     box-shadow: 0 4px 6px rgba(0,0,0,0.1);
   }
   ```

5. **Add Branding**
   - Create logo (simple text or icon)
   - Add favicon
   - Update page title
   - Add meta tags for SEO

6. **Polish Components**
   - Consistent button styles
   - Consistent card styles
   - Consistent form input styles
   - Hover effects
   - Focus states
   - Active states

**Implementation Steps**:

```typescript
// Update globals.css
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap');

* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  font-family: 'Inter', sans-serif;
  background-color: var(--background);
  color: var(--text);
}

.btn {
  padding: 0.5rem 1rem;
  border-radius: 0.375rem;
  font-weight: 500;
  transition: all 0.2s;
  cursor: pointer;
}

.btn-primary {
  background-color: var(--primary);
  color: white;
}

.btn-primary:hover {
  background-color: #2563EB;
  transform: translateY(-1px);
}

.card {
  background: white;
  border-radius: 0.5rem;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
  padding: 1.5rem;
  transition: box-shadow 0.2s;
}

.card:hover {
  box-shadow: 0 4px 6px rgba(0,0,0,0.1);
}
```

**Testing**:
- [ ] Colors consistent across all pages
- [ ] Typography readable and consistent
- [ ] Spacing consistent
- [ ] Animations smooth (not jarring)
- [ ] Hover effects work
- [ ] Focus states visible (accessibility)
- [ ] Logo and favicon visible

**Time Estimate**: 45-60 minutes

**Acceptance Criteria**:
- ✅ Consistent color scheme
- ✅ Professional typography
- ✅ Consistent spacing
- ✅ Smooth animations
- ✅ Branding elements (logo, favicon)
- ✅ Polished component styles
- ✅ Good hover/focus states

---

## End-to-End Testing

**Objective**: Test complete user flow dari login sampai logout

**Test Scenarios**:

### Scenario 1: New User Login
1. Open app → redirected to login
2. Enter demo credentials
3. Click login → redirected to dashboard
4. See empty watchlist message
5. Click "Add Asset" button
6. Select BTC from modal
7. Click "Add to Watchlist"
8. See BTC in watchlist with price
9. Wait 30 seconds → price updates
10. Click logout → redirected to login

**Expected**: All steps work without errors

---

### Scenario 2: Filter & Sort
1. Login to dashboard
2. Add 5 assets (2 crypto, 2 stocks, 1 commodity)
3. Click filter → select "Crypto"
4. See only 2 crypto assets
5. Click sort → select "Top Gainer"
6. See assets sorted by % change
7. Reset filter → see all 5 assets

**Expected**: Filtering and sorting work correctly

---

### Scenario 3: Mobile Experience
1. Open app on mobile (or DevTools 375px)
2. Login
3. Navigate to dashboard
4. See mobile-friendly layout
5. Tap "Add Asset" → modal opens full-screen
6. Scroll asset list → smooth scrolling
7. Tap asset → added to watchlist
8. Tap remove button → confirmation shows
9. Confirm → asset removed

**Expected**: Mobile experience smooth and usable

---

### Scenario 4: Error Handling
1. Login to dashboard
2. Stop backend server
3. Wait for auto-refresh
4. See error message
5. Click retry button
6. See "Connection failed" message
7. Start backend server
8. Click retry → data loads successfully

**Expected**: Errors handled gracefully, retry works

---

### Scenario 5: Performance
1. Login to dashboard
2. Add 10 assets to watchlist
3. Measure page load time → < 3 seconds
4. Click filter → UI updates < 500ms
5. Click sort → UI updates < 500ms
6. Auto-refresh → no UI freeze
7. Open DevTools → no console errors

**Expected**: Performance meets targets

---

## Day 6 Checklist

### Morning Tasks
- [ ] 6.1 Filter & Sort Features (45-60 min)
  - [ ] FilterBar component
  - [ ] SortDropdown component
  - [ ] Update Dashboard with filters
  - [ ] Test all combinations

- [ ] 6.2 Responsive Design (45-60 min)
  - [ ] Define breakpoints
  - [ ] Update Navigation
  - [ ] Update Dashboard layout
  - [ ] Update AssetList
  - [ ] Update AssetModal
  - [ ] Test on multiple devices

- [ ] 6.3 Error Handling & Loading States (30-45 min)
  - [ ] LoadingSpinner component
  - [ ] ErrorMessage component
  - [ ] Update Dashboard with loading/error states
  - [ ] Update API client with error interceptor
  - [ ] Test error scenarios

- [ ] 6.4 Price Updates (30-45 min)
  - [ ] Auto-refresh every 30 seconds
  - [ ] Last update timestamp
  - [ ] Manual refresh button
  - [ ] Refresh indicator
  - [ ] Test auto-refresh

### Afternoon Tasks
- [ ] 6.5 Remove from Watchlist (20-30 min)
  - [ ] Delete button on AssetCard
  - [ ] Confirmation dialog
  - [ ] DELETE API call
  - [ ] Update UI after delete
  - [ ] Test delete flow

- [ ] 6.6 Settings/Config Page (30-45 min) - OPTIONAL
  - [ ] Create Settings page
  - [ ] Save settings to localStorage
  - [ ] Load settings on app start
  - [ ] Apply settings to app
  - [ ] Test settings persistence

- [ ] 6.7 CSS/Styling Improvements (45-60 min)
  - [ ] Define color scheme
  - [ ] Update typography
  - [ ] Consistent spacing
  - [ ] Component animations
  - [ ] Add branding (logo, favicon)
  - [ ] Polish all components

### End-to-End Testing
- [ ] Test Scenario 1: New User Login
- [ ] Test Scenario 2: Filter & Sort
- [ ] Test Scenario 3: Mobile Experience
- [ ] Test Scenario 4: Error Handling
- [ ] Test Scenario 5: Performance

---

## Success Criteria

Day 6 dianggap selesai jika:

- ✅ Filter by category works (Crypto/Stock/Commodity/Currency)
- ✅ Sort by price/change/top gainer works
- ✅ App responsive on mobile (320px), tablet (768px), desktop (1024px+)
- ✅ Loading spinner shows while fetching data
- ✅ Error messages display gracefully
- ✅ Retry button works after errors
- ✅ Auto-refresh every 30 seconds
- ✅ Manual refresh button works
- ✅ Can remove assets from watchlist
- ✅ Confirmation dialog before delete
- ✅ Consistent color scheme and typography
- ✅ Smooth animations and transitions
- ✅ Logo and favicon added
- ✅ All end-to-end test scenarios pass
- ✅ No console errors
- ✅ Page load time < 3 seconds
- ✅ App looks professional and polished

---

## Troubleshooting

### Issue: Filter tidak update asset list
**Solution**: 
- Check useEffect dependencies
- Verify API call includes query params
- Check backend API returns filtered data

### Issue: Auto-refresh menyebabkan UI freeze
**Solution**:
- Use setIsRefreshing state
- Don't re-render entire component
- Only update asset data, not entire state

### Issue: Mobile layout broken
**Solution**:
- Check Tailwind breakpoints (sm:, md:, lg:)
- Test with actual device, not just DevTools
- Verify viewport meta tag in layout.tsx

### Issue: Delete tidak remove dari UI
**Solution**:
- Check state update: `setWatchlist(prev => prev.filter(...))`
- Verify API returns 200 OK
- Check asset ID matches

### Issue: Styling tidak konsisten
**Solution**:
- Use CSS variables for colors
- Create reusable component classes
- Use Tailwind utility classes consistently

---

## Next Steps (Day 7)

Setelah Day 6 selesai, lanjut ke Day 7:
- Backend deployment ke Tencent Cloud
- Frontend deployment ke Vercel/Tencent Cloud
- Setup domain dan SSL
- Final testing di production
- Documentation

---

## Resources

- **Tailwind CSS Docs**: https://tailwindcss.com/docs
- **Next.js Docs**: https://nextjs.org/docs
- **React Hooks**: https://react.dev/reference/react
- **Responsive Design**: https://web.dev/responsive-web-design-basics/
- **Accessibility**: https://www.w3.org/WAI/WCAG21/quickref/

---

**Good luck! 🚀**
