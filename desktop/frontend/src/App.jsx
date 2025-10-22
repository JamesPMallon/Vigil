import { useState, useEffect } from 'react'
import {
  GetDomains, AddDomain, UpdateDomain, DeleteDomain, CheckDomainNow,
  GetConfig, SetServerURL, Login, Register, Logout, IsAuthenticated,
  GetGroups, CreateGroup, UpdateGroup, DeleteGroup, GetGroupDomains,
  GetPublicGroups, GetSubscriptions, SubscribeToGroup, UnsubscribeFromGroup,
  AddDomainWithGroup, UpdateDomainWithGroup
} from '../wailsjs/go/main/App'
import './App.css'


function App() {
  // Navigation state
  const [currentView, setCurrentView] = useState('domains') // 'domains', 'groups', 'public'

  // Domain state
  const [domains, setDomains] = useState([])
  const [showAddForm, setShowAddForm] = useState(false)
  const [newDomain, setNewDomain] = useState('')
  const [newDisplayName, setNewDisplayName] = useState('')
  const [newGroupId, setNewGroupId] = useState('')
  const [newInterval, setNewInterval] = useState(300)
  const [editingId, setEditingId] = useState(null)
  const [editDomain, setEditDomain] = useState('')
  const [editDisplayName, setEditDisplayName] = useState('')
  const [editGroupId, setEditGroupId] = useState('')
  const [editInterval, setEditInterval] = useState(300)
  const [loading, setLoading] = useState(false)
  const [checkingDomains, setCheckingDomains] = useState(new Set())

  // Group state
  const [groups, setGroups] = useState([])
  const [showAddGroupForm, setShowAddGroupForm] = useState(false)
  const [newGroupName, setNewGroupName] = useState('')
  const [newGroupIsPublic, setNewGroupIsPublic] = useState(false)
  const [editingGroupId, setEditingGroupId] = useState(null)
  const [editGroupName, setEditGroupName] = useState('')
  const [editGroupIsPublic, setEditGroupIsPublic] = useState(false)
  const [selectedGroupId, setSelectedGroupId] = useState(null)
  const [groupDomains, setGroupDomains] = useState([])

  // Public groups state
  const [publicGroups, setPublicGroups] = useState([])
  const [subscriptions, setSubscriptions] = useState([])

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
      loadGroups()
      loadPublicGroups()
      loadSubscriptions()
      const interval = setInterval(() => {
        loadDomains()
        if (selectedGroupId) {
          loadGroupDomains(selectedGroupId)
        }
      }, 5000)
      return () => clearInterval(interval)
    }
  }, [authenticated])

  useEffect(() => {
    if (selectedGroupId) {
      loadGroupDomains(selectedGroupId)
    }
  }, [selectedGroupId])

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

  const loadGroups = async () => {
    try {
      const data = await GetGroups()
      setGroups(data || [])
    } catch (error) {
      console.error('Failed to load groups:', error)
    }
  }

  const loadPublicGroups = async () => {
    try {
      const data = await GetPublicGroups()
      setPublicGroups(data || [])
    } catch (error) {
      console.error('Failed to load public groups:', error)
    }
  }

  const loadSubscriptions = async () => {
    try {
      const data = await GetSubscriptions()
      setSubscriptions(data || [])
    } catch (error) {
      console.error('Failed to load subscriptions:', error)
    }
  }

  const loadGroupDomains = async (groupId) => {
    try {
      const data = await GetGroupDomains(groupId)
      setGroupDomains(data || [])
    } catch (error) {
      console.error('Failed to load group domains:', error)
    }
  }

  const handleAddDomain = async (e) => {
    e.preventDefault()
    if (!newDomain.trim()) return

    setLoading(true)
    try {
      const displayName = newDisplayName.trim() || null
      const groupId = newGroupId ? parseInt(newGroupId) : null

      const domain = await AddDomainWithGroup(
        newDomain,
        displayName,
        groupId,
        newInterval
      )

      setNewDomain('')
      setNewDisplayName('')
      setNewGroupId('')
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
      const displayName = editDisplayName.trim() || null
      const groupId = editGroupId ? parseInt(editGroupId) : null

      await UpdateDomainWithGroup(id, editDomain, displayName, groupId, editInterval)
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
    setEditDisplayName(domain.displayName || '')
    setEditGroupId(domain.groupId || '')
    setEditInterval(domain.checkInterval)
  }

  const cancelEdit = () => {
    setEditingId(null)
    setEditDomain('')
    setEditDisplayName('')
    setEditGroupId('')
    setEditInterval(300)
  }

  // Group handlers
  const handleCreateGroup = async (e) => {
    e.preventDefault()
    if (!newGroupName.trim()) return

    setLoading(true)
    try {
      await CreateGroup(newGroupName, newGroupIsPublic)
      setNewGroupName('')
      setNewGroupIsPublic(false)
      setShowAddGroupForm(false)
      await loadGroups()
      await loadPublicGroups()
    } catch (error) {
      console.error('Failed to create group:', error)
      alert('Failed to create group: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const handleUpdateGroup = async (id) => {
    if (!editGroupName.trim()) return

    setLoading(true)
    try {
      await UpdateGroup(id, editGroupName, editGroupIsPublic)
      setEditingGroupId(null)
      await loadGroups()
      await loadPublicGroups()
    } catch (error) {
      console.error('Failed to update group:', error)
      alert('Failed to update group: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const handleDeleteGroup = async (id) => {
    if (!confirm('Are you sure you want to delete this group? Domains in this group will not be deleted.')) return

    setLoading(true)
    try {
      await DeleteGroup(id)
      await loadGroups()
      await loadDomains()
      if (selectedGroupId === id) {
        setSelectedGroupId(null)
      }
    } catch (error) {
      console.error('Failed to delete group:', error)
      alert('Failed to delete group: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const startEditGroup = (group) => {
    setEditingGroupId(group.id)
    setEditGroupName(group.name)
    setEditGroupIsPublic(group.isPublic)
  }

  const cancelEditGroup = () => {
    setEditingGroupId(null)
    setEditGroupName('')
    setEditGroupIsPublic(false)
  }

  const handleSubscribe = async (groupId) => {
    setLoading(true)
    try {
      await SubscribeToGroup(groupId)
      await loadSubscriptions()
      alert('Successfully subscribed to group!')
    } catch (error) {
      console.error('Failed to subscribe:', error)
      alert('Failed to subscribe: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const handleUnsubscribe = async (groupId) => {
    if (!confirm('Are you sure you want to unsubscribe from this group?')) return

    setLoading(true)
    try {
      await UnsubscribeFromGroup(groupId)
      await loadSubscriptions()
      alert('Successfully unsubscribed from group!')
    } catch (error) {
      console.error('Failed to unsubscribe:', error)
      alert('Failed to unsubscribe: ' + error)
    } finally {
      setLoading(false)
    }
  }

  const isSubscribed = (groupId) => {
    return subscriptions.some(sub => sub.groupId === groupId)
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
            className="btn btn-secondary"
            onClick={handleLogout}
          >
            Logout
          </button>
        </div>
      </header>

      {/* Navigation Tabs */}
      <div className="nav-tabs">
        <button
          className={currentView === 'domains' ? 'active' : ''}
          onClick={() => {
            setCurrentView('domains')
            setShowAddForm(false)
            setShowAddGroupForm(false)
          }}
        >
          My Domains ({domains.length})
        </button>
        <button
          className={currentView === 'groups' ? 'active' : ''}
          onClick={() => {
            setCurrentView('groups')
            setShowAddForm(false)
            setShowAddGroupForm(false)
          }}
        >
          My Groups ({groups.length})
        </button>
        <button
          className={currentView === 'public' ? 'active' : ''}
          onClick={() => {
            setCurrentView('public')
            setShowAddForm(false)
            setShowAddGroupForm(false)
          }}
        >
          Public Groups ({publicGroups.length})
        </button>
      </div>

      {/* Domain Management View */}
      {currentView === 'domains' && (
        <>
          <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '10px 20px'}}>
            <h2>My Domains</h2>
            <button
              className="btn btn-primary"
              onClick={() => setShowAddForm(!showAddForm)}
              disabled={loading}
            >
              {showAddForm ? 'Cancel' : 'Add Domain'}
            </button>
          </div>

          {showAddForm && (
            <div className="add-form">
              <form onSubmit={handleAddDomain}>
                <div className="form-group">
                  <label>Domain URL</label>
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
                  <label>Display Name (optional)</label>
                  <input
                    type="text"
                    placeholder="e.g., Production API"
                    value={newDisplayName}
                    onChange={(e) => setNewDisplayName(e.target.value)}
                    disabled={loading}
                  />
                </div>
                <div className="form-group">
                  <label>Group (optional)</label>
                  <select
                    value={newGroupId}
                    onChange={(e) => setNewGroupId(e.target.value)}
                    disabled={loading}
                  >
                    <option value="">No Group</option>
                    {groups.map(group => (
                      <option key={group.id} value={group.id}>
                        {group.name} {group.isPublic ? '(Public)' : '(Private)'}
                      </option>
                    ))}
                  </select>
                </div>
                <div className="form-group">
                  <label>Check Interval (seconds)</label>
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
                  {loading ? 'Adding...' : 'Add Domain'}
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
                      <div className="form-group">
                        <label>Domain URL</label>
                        <input
                          type="text"
                          value={editDomain}
                          onChange={(e) => setEditDomain(e.target.value)}
                          disabled={loading}
                        />
                      </div>
                      <div className="form-group">
                        <label>Display Name</label>
                        <input
                          type="text"
                          placeholder="Optional"
                          value={editDisplayName}
                          onChange={(e) => setEditDisplayName(e.target.value)}
                          disabled={loading}
                        />
                      </div>
                      <div className="form-group">
                        <label>Group</label>
                        <select
                          value={editGroupId}
                          onChange={(e) => setEditGroupId(e.target.value)}
                          disabled={loading}
                        >
                          <option value="">No Group</option>
                          {groups.map(group => (
                            <option key={group.id} value={group.id}>
                              {group.name}
                            </option>
                          ))}
                        </select>
                      </div>
                      <div className="form-group">
                        <label>Check Interval (seconds)</label>
                        <input
                          type="number"
                          min="60"
                          value={editInterval}
                          onChange={(e) => setEditInterval(parseInt(e.target.value))}
                          disabled={loading}
                        />
                      </div>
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
                        <div>
                          <h3>{domain.displayName || domain.domain}</h3>
                          {domain.displayName && (
                            <small style={{color: '#718096'}}>{domain.domain}</small>
                          )}
                          {domain.groupId && (
                            <span style={{marginLeft: '8px', padding: '2px 8px', background: '#4299E1', color: 'white', borderRadius: '4px', fontSize: '12px'}}>
                              {groups.find(g => g.id === domain.groupId)?.name || 'Group'}
                            </span>
                          )}
                        </div>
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
        </>
      )}

      {/* Groups Management View */}
      {currentView === 'groups' && (
        <>
          <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '10px 20px'}}>
            <h2>My Groups</h2>
            <button
              className="btn btn-primary"
              onClick={() => setShowAddGroupForm(!showAddGroupForm)}
              disabled={loading}
            >
              {showAddGroupForm ? 'Cancel' : 'Create Group'}
            </button>
          </div>

          {showAddGroupForm && (
            <div className="add-form">
              <form onSubmit={handleCreateGroup}>
                <div className="form-group">
                  <label>Group Name</label>
                  <input
                    type="text"
                    placeholder="e.g., Production Servers"
                    value={newGroupName}
                    onChange={(e) => setNewGroupName(e.target.value)}
                    disabled={loading}
                    required
                  />
                </div>
                <div className="form-group">
                  <label style={{display: 'flex', alignItems: 'center', gap: '8px'}}>
                    <input
                      type="checkbox"
                      checked={newGroupIsPublic}
                      onChange={(e) => setNewGroupIsPublic(e.target.checked)}
                      disabled={loading}
                    />
                    Make this group public (others can subscribe)
                  </label>
                </div>
                <button type="submit" className="btn btn-success" disabled={loading}>
                  {loading ? 'Creating...' : 'Create Group'}
                </button>
              </form>
            </div>
          )}

          <div className="domains-list">
            {groups.length === 0 ? (
              <div className="empty-state">
                <p>No groups yet. Create one to organize your domains!</p>
              </div>
            ) : (
              groups.map((group) => (
                <div key={group.id} className="domain-card">
                  {editingGroupId === group.id ? (
                    <div className="edit-form">
                      <div className="form-group">
                        <label>Group Name</label>
                        <input
                          type="text"
                          value={editGroupName}
                          onChange={(e) => setEditGroupName(e.target.value)}
                          disabled={loading}
                        />
                      </div>
                      <div className="form-group">
                        <label style={{display: 'flex', alignItems: 'center', gap: '8px'}}>
                          <input
                            type="checkbox"
                            checked={editGroupIsPublic}
                            onChange={(e) => setEditGroupIsPublic(e.target.checked)}
                            disabled={loading}
                          />
                          Public group
                        </label>
                      </div>
                      <button
                        className="btn btn-success"
                        onClick={() => handleUpdateGroup(group.id)}
                        disabled={loading}
                      >
                        Save
                      </button>
                      <button
                        className="btn btn-secondary"
                        onClick={cancelEditGroup}
                        disabled={loading}
                      >
                        Cancel
                      </button>
                    </div>
                  ) : (
                    <>
                      <div className="domain-header">
                        <div>
                          <h3>{group.name}</h3>
                          <small style={{color: '#718096'}}>
                            {group.isPublic ? '🌐 Public Group' : '🔒 Private Group'}
                          </small>
                        </div>
                        <div className="domain-actions">
                          <button
                            className="btn btn-small"
                            onClick={() => {
                              setSelectedGroupId(group.id)
                              loadGroupDomains(group.id)
                            }}
                            title="View domains"
                          >
                            👁
                          </button>
                          <button
                            className="btn btn-small"
                            onClick={() => startEditGroup(group)}
                            disabled={loading}
                            title="Edit"
                          >
                            ✎
                          </button>
                          <button
                            className="btn btn-small btn-danger"
                            onClick={() => handleDeleteGroup(group.id)}
                            disabled={loading}
                            title="Delete"
                          >
                            ✕
                          </button>
                        </div>
                      </div>

                      {selectedGroupId === group.id && (
                        <div style={{marginTop: '10px', padding: '10px', borderRadius: '4px'}}>
                          <h4>Domains in this group:</h4>
                          {groupDomains.length === 0 ? (
                            <p style={{color: '#718096'}}>No domains in this group yet.</p>
                          ) : (
                            <ul style={{margin: '10px 0', paddingLeft: '20px'}}>
                              {groupDomains.map(d => (
                                <li key={d.id} style={{marginBottom: '5px'}}>
                                  {d.displayName || d.domain}
                                  {d.status && (
                                    <span style={{marginLeft: '8px', color: d.status.isUp ? '#48BB78' : '#F56565'}}>
                                      ({d.status.isUp ? 'Up' : 'Down'})
                                    </span>
                                  )}
                                </li>
                              ))}
                            </ul>
                          )}
                        </div>
                      )}
                    </>
                  )}
                </div>
              ))
            )}
          </div>
        </>
      )}

      {/* Public Groups Browser */}
      {currentView === 'public' && (
        <>
          <div style={{padding: '10px 20px'}}>
            <h2>Public Groups</h2>
            <p style={{color: '#718096'}}>Subscribe to public groups to receive notifications about their domains.</p>
          </div>

          <div className="domains-list">
            {publicGroups.length === 0 ? (
              <div className="empty-state">
                <p>No public groups available yet.</p>
              </div>
            ) : (
              publicGroups.map((group) => {
                const subscribed = isSubscribed(group.id)
                return (
                  <div key={group.id} className="domain-card">
                    <div className="domain-header">
                      <div>
                        <h3>🌐 {group.name}</h3>
                        <small style={{color: '#718096'}}>
                          Created by: User #{group.userId}
                        </small>
                      </div>
                      <div className="domain-actions">
                        <button
                          className="btn btn-small"
                          onClick={() => {
                            setSelectedGroupId(group.id)
                            loadGroupDomains(group.id)
                          }}
                          title="View domains"
                        >
                          👁 View
                        </button>
                        {subscribed ? (
                          <button
                            className="btn btn-small btn-danger"
                            onClick={() => handleUnsubscribe(group.id)}
                            disabled={loading}
                          >
                            Unsubscribe
                          </button>
                        ) : (
                          <button
                            className="btn btn-small btn-primary"
                            onClick={() => handleSubscribe(group.id)}
                            disabled={loading}
                          >
                            Subscribe
                          </button>
                        )}
                      </div>
                    </div>

                    {selectedGroupId === group.id && subscribed && (
                      <div style={{marginTop: '10px', padding: '10px', borderRadius: '4px'}}>
                        <h4>Domains in this group:</h4>
                        {groupDomains.length === 0 ? (
                          <p style={{color: '#718096'}}>No domains in this group yet.</p>
                        ) : (
                          <ul style={{margin: '10px 0', paddingLeft: '20px'}}>
                            {groupDomains.map(d => (
                              <li key={d.id} style={{marginBottom: '5px'}}>
                                {d.displayName || d.domain}
                                {d.status && (
                                  <span style={{marginLeft: '8px', color: d.status.isUp ? '#48BB78' : '#F56565'}}>
                                    ({d.status.isUp ? 'Up' : 'Down'})
                                  </span>
                                )}
                              </li>
                            ))}
                          </ul>
                        )}
                      </div>
                    )}
                  </div>
                )
              })
            )}
          </div>
        </>
      )}
    </div>
  )
}

export default App
