import { useState, useEffect } from 'react'
import { GetDomains, AddDomain, UpdateDomain, DeleteDomain, CheckDomainNow } from '../wailsjs/go/main/App'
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

  useEffect(() => {
    loadDomains()
    const interval = setInterval(loadDomains, 5000)
    return () => clearInterval(interval)
  }, [])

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

      // Show checking indicator for the new domain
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

      // Show checking indicator for the updated domain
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

  return (
    <div className="app">
      <header className="header">
        <h1>Vigil</h1>
        <button
          className="btn btn-primary"
          onClick={() => setShowAddForm(!showAddForm)}
          disabled={loading}
        >
          {showAddForm ? 'Cancel' : 'Add Domain'}
        </button>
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
