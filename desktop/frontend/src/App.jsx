import { useState, useEffect } from 'react'
import {
  GetDomains, AddDomain, UpdateDomain, DeleteDomain, CheckDomainNow,
  GetConfig, SetServerURL, Login, Register, Logout, IsAuthenticated
} from '../wailsjs/go/main/App'
import './App.css'

function App() {
  const [domains, setDomains] = useState([])
  const [showAddForm, setShowAddForm] = useState(false)
  const [newDomain, setNewDomain] = useState('')
  const [newInterval, setNewInterval] = useState(300)
  const [editingId, setEditingId] = useState(null)
  const [editDomain, setEditDomain] = useState('')
  const [editInterval, setEditInterval] = useState(300)
  const [loading, setLoading] = useState(false)
  const [checkingDomains, setCheckingDomains] = useState(new Set())

  // Auth state
  const [authenticated, setAuthenticated] = useState(false)
  const [config, setConfig] = useState(null)
  const [showAuth, setShowAuth] = useState(false)
  const [authMode, setAuthMode] = useState('login') // 'login' or 'register'
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [serverURL, setServerURLState] = useState('')
  const [showSettings, setShowSettings] = useState(false)

  useEffect(() => {
    checkAuthStatus()
  }, [])

  useEffect(() => {
    if (authenticated) {
      loadDomains()
      const interval = setInterval(loadDomains, 5000)
      return () => clearInterval(interval)
    }
  }, [authenticated])

  const checkAuthStatus = async () => {
    try {
      const isAuth = await IsAuthenticated()
      setAuthenticated(isAuth)

      const cfg = await GetConfig()
      setConfig(cfg)
      setServerURLState(cfg?.serverUrl || '')

      if (!isAuth) {
        setShowAuth(true)
      }
    } catch (error) {
      console.error('Failed to check auth status:', error)
    }
  }

  const handleSetServerURL = async (e) => {
    e.preventDefault()
    if (!serverURL.trim()) return

    setLoading(true)
    try {
      await SetServerURL(serverURL)
      setShowSettings(false)
      setShowAuth(true)
      await checkAuthStatus()
    } catch (error) {
      alert('Failed to set server URL: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const handleAuth = async (e) => {
    e.preventDefault()
    if (!email.trim() || !password.trim()) return

    setLoading(true)
    try {
      if (authMode === 'login') {
        await Login(email, password)
      } else {
        await Register(email, password)
      }
      setShowAuth(false)
      setEmail('')
      setPassword('')
      await checkAuthStatus()
    } catch (error) {
      alert(`${authMode === 'login' ? 'Login' : 'Registration'} failed: ` + error)
    } finally {
      setLoading(false)
    }
  }

  const handleLogout = async () => {
    try {
      await Logout()
      setAuthenticated(false)
      setShowAuth(true)
    } catch (error) {
      console.error('Logout failed:', error)
    }
  }

  const loadDomains = async () => {
    try {
      const data = await GetDomains()
      setDomains(data || [])
    } catch (error) {
      console.error('Failed to load domains:', error)
    }
  }

  const handleAddDomain = async (e) => {
    e.preventDefault()
    if (!newDomain.trim()) return

    setLoading(true)
    try {
      const domain = await AddDomain(newDomain, newInterval)
      setNewDomain('')
      setNewInterval(300)
      setShowAddForm(false)
      await loadDomains()

      if (domain && domain.id) {
        setCheckingDomains(prev => new Set([...prev, domain.id]))
        setTimeout(() => {
          setCheckingDomains(prev => {
            const next = new Set(prev)
            next.delete(domain.id)
            return next
          })
          loadDomains()
        }, 2000)
      }
    } catch (error) {
      console.error('Failed to add domain:', error)
      alert('Failed to add domain: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const handleUpdateDomain = async (id) => {
    if (!editDomain.trim()) return

    setLoading(true)
    try {
      await UpdateDomain(id, editDomain, editInterval)
      setEditingId(null)
      await loadDomains()

      setCheckingDomains(prev => new Set([...prev, id]))
      setTimeout(() => {
        setCheckingDomains(prev => {
          const next = new Set(prev)
          next.delete(id)
          return next
        })
        loadDomains()
      }, 2000)
    } catch (error) {
      console.error('Failed to update domain:', error)
      alert('Failed to update domain: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const handleDeleteDomain = async (id) => {
    if (!confirm('Are you sure you want to delete this domain?')) return

    setLoading(true)
    try {
      await DeleteDomain(id)
      await loadDomains()
    } catch (error) {
      console.error('Failed to delete domain:', error)
      alert('Failed to delete domain: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const handleCheckNow = async (id) => {
    setCheckingDomains(prev => new Set([...prev, id]))
    try {
      await CheckDomainNow(id)
      setTimeout(loadDomains, 1000)
    } catch (error) {
      console.error('Failed to check domain:', error)
      alert('Failed to check domain: ' + error)
    } finally {
      setTimeout(() => {
        setCheckingDomains(prev => {
          const next = new Set(prev)
          next.delete(id)
          return next
        })
      }, 1000)
    }
  }

  const startEdit = (domain) => {
    setEditingId(domain.id)
    setEditDomain(domain.domain)
    setEditInterval(domain.checkInterval)
  }

  const cancelEdit = () => {
    setEditingId(null)
    setEditDomain('')
    setEditInterval(300)
  }

  const getStatusClass = (domain) => {
    if (!domain.status) return 'unknown'
    if (!domain.status.isUp) return 'down'
    if (domain.status.sslDaysLeft <= 1) return 'critical'
    if (domain.status.sslDaysLeft <= 7) return 'warning'
    if (domain.status.sslDaysLeft <= 30) return 'caution'
    return 'up'
  }

  const formatTimestamp = (timestamp) => {
    if (!timestamp) return 'Never'
    const date = new Date(timestamp)
    return date.toLocaleString()
  }

  // Settings screen
  if (showSettings) {
    return (
      <div className="app">
        <div className="auth-container">
          <div className="auth-card">
            <h1>⚙️ Vigil Setup</h1>
            <p>Enter your Vigil server URL to get started</p>
            <form onSubmit={handleSetServerURL}>
              <div className="form-group">
                <label>Server URL</label>
                <input
                  type="url"
                  placeholder="http://localhost:8080"
                  value={serverURL}
                  onChange={(e) => setServerURLState(e.target.value)}
                  disabled={loading}
                  required
                />
                <small>Example: http://localhost:8080 or https://vigil.yourdomain.com</small>
              </div>
              <button type="submit" className="btn btn-primary btn-block" disabled={loading}>
                {loading ? 'Connecting...' : 'Continue'}
              </button>
            </form>
          </div>
        </div>
      </div>
    )
  }

  // Auth screen
  if (showAuth || !authenticated) {
    return (
      <div className="app">
        <div className="auth-container">
          <div className="auth-card">
            <h1>🛡️ Vigil</h1>
            <p>Domain & SSL Certificate Monitor</p>

            <div className="auth-tabs">
              <button
                className={authMode === 'login' ? 'active' : ''}
                onClick={() => setAuthMode('login')}
              >
                Login
              </button>
              <button
                className={authMode === 'register' ? 'active' : ''}
                onClick={() => setAuthMode('register')}
              >
                Register
              </button>
            </div>

            <form onSubmit={handleAuth}>
              <div className="form-group">
                <label>Email</label>
                <input
                  type="email"
                  placeholder="you@example.com"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  disabled={loading}
                  required
                />
              </div>
              <div className="form-group">
                <label>Password</label>
                <input
                  type="password"
                  placeholder="••••••••"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  disabled={loading}
                  required
                  minLength={6}
                />
              </div>
              <button type="submit" className="btn btn-primary btn-block" disabled={loading}>
                {loading ? 'Please wait...' : (authMode === 'login' ? 'Login' : 'Create Account')}
              </button>
            </form>

            <div className="auth-footer">
              <small>Server: {config?.serverUrl || 'Not configured'}</small>
              <button className="btn-link" onClick={() => setShowSettings(true)}>
                Change Server
              </button>
            </div>
          </div>
        </div>
      </div>
    )
  }

  // Main app screen
  return (
    <div className="app">
      <header className="header">
        <div>
          <h1>Vigil</h1>
          <small style={{color: '#718096'}}>{config?.email}</small>
        </div>
        <div style={{display: 'flex', gap: '10px'}}>
          <button
            className="btn btn-secondary"
            onClick={() => setShowSettings(true)}
            title="Settings"
          >
            ⚙️
          </button>
          <button
            className="btn btn-primary"
            onClick={() => setShowAddForm(!showAddForm)}
            disabled={loading}
          >
            {showAddForm ? 'Cancel' : 'Add Domain'}
          </button>
          <button
            className="btn btn-secondary"
            onClick={handleLogout}
          >
            Logout
          </button>
        </div>
      </header>

      {showAddForm && (
        <div className="add-form">
          <form onSubmit={handleAddDomain}>
            <div className="form-group">
              <input
                type="text"
                placeholder="example.com or https://example.com"
                value={newDomain}
                onChange={(e) => setNewDomain(e.target.value)}
                disabled={loading}
                required
              />
            </div>
            <div className="form-group">
              <label>Check Interval (seconds):</label>
              <input
                type="number"
                min="60"
                value={newInterval}
                onChange={(e) => setNewInterval(parseInt(e.target.value))}
                disabled={loading}
                required
              />
            </div>
            <button type="submit" className="btn btn-success" disabled={loading}>
              {loading ? 'Adding...' : 'Add'}
            </button>
          </form>
        </div>
      )}

      <div className="domains-list">
        {domains.length === 0 ? (
          <div className="empty-state">
            <p>No domains configured. Add one to get started!</p>
          </div>
        ) : (
          domains.map((domain) => (
            <div key={domain.id} className={`domain-card ${getStatusClass(domain)}`}>
              {checkingDomains.has(domain.id) && (
                <div className="checking-overlay">
                  <div className="spinner"></div>
                </div>
              )}
              {editingId === domain.id ? (
                <div className="edit-form">
                  <input
                    type="text"
                    value={editDomain}
                    onChange={(e) => setEditDomain(e.target.value)}
                    disabled={loading}
                  />
                  <input
                    type="number"
                    min="60"
                    value={editInterval}
                    onChange={(e) => setEditInterval(parseInt(e.target.value))}
                    disabled={loading}
                  />
                  <button
                    className="btn btn-success"
                    onClick={() => handleUpdateDomain(domain.id)}
                    disabled={loading}
                  >
                    Save
                  </button>
                  <button
                    className="btn btn-secondary"
                    onClick={cancelEdit}
                    disabled={loading}
                  >
                    Cancel
                  </button>
                </div>
              ) : (
                <>
                  <div className="domain-header">
                    <h3>{domain.domain}</h3>
                    <div className="domain-actions">
                      <button
                        className="btn btn-small"
                        onClick={() => handleCheckNow(domain.id)}
                        disabled={loading}
                        title="Check now"
                      >
                        ⟳
                      </button>
                      <button
                        className="btn btn-small"
                        onClick={() => startEdit(domain)}
                        disabled={loading}
                        title="Edit"
                      >
                        ✎
                      </button>
                      <button
                        className="btn btn-small btn-danger"
                        onClick={() => handleDeleteDomain(domain.id)}
                        disabled={loading}
                        title="Delete"
                      >
                        ✕
                      </button>
                    </div>
                  </div>

                  <div className="domain-info">
                    <div className="info-row">
                      <span className="label">Status:</span>
                      <span className="value">
                        {!domain.status ? 'Unknown' :
                         domain.status.isUp ? `Up (${domain.status.httpStatus})` : 'Down'}
                      </span>
                    </div>

                    {domain.status && domain.status.isUp && domain.status.sslExpiry && (
                      <>
                        <div className="info-row">
                          <span className="label">SSL Expires:</span>
                          <span className="value">
                            {formatTimestamp(domain.status.sslExpiry)}
                          </span>
                        </div>
                        <div className="info-row">
                          <span className="label">Days Left:</span>
                          <span className="value ssl-days">
                            {domain.status.sslDaysLeft} days
                          </span>
                        </div>
                      </>
                    )}

                    {domain.status && !domain.status.isUp && domain.status.errorMessage && (
                      <div className="info-row error">
                        <span className="label">Error:</span>
                        <span className="value">{domain.status.errorMessage}</span>
                      </div>
                    )}

                    <div className="info-row">
                      <span className="label">Check Interval:</span>
                      <span className="value">{domain.checkInterval}s</span>
                    </div>

                    <div className="info-row">
                      <span className="label">Last Checked:</span>
                      <span className="value">{formatTimestamp(domain.lastChecked)}</span>
                    </div>
                  </div>
                </>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  )
}

export default App
