import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Link, useNavigate, Navigate } from 'react-router-dom';
import { motion, AnimatePresence } from 'motion/react';
import { LogOut, Plus, Edit, Trash2, History, Package, X, Download, Filter, Search } from 'lucide-react';
import { Item, HistoryEntry, User } from './types';
import { authService, fetchWithAuth } from './services/api';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

// --- Components ---

function Login({ onLogin }: { onLogin: (user: User) => void }) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await fetch('/user/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      });
      
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || data.message || 'Ошибка входа');
      
      const token = data.access_token || data.AccessToken || data.token;
      if (token) {
        authService.setToken(token);
        const payload = authService.parseJwt(token);
        const roles = payload.roles || (payload.role ? [payload.role] : ['viewer']);
        onLogin({ email: payload.email || payload.sub, roles });
        navigate('/');
      }
    } catch (err: any) {
      alert(err.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center p-6 bg-[var(--bg)]">
      <motion.div 
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        className="w-full max-w-[400px] bg-white rounded-2xl shadow-[0_20px_50px_-10px_rgba(15,23,42,0.1)] border border-[var(--border)] overflow-hidden"
      >
        <div className="bg-[#F8FAFC] px-10 py-10 border-b border-[var(--border)] text-center">
          <div className="inline-flex items-center justify-center w-14 h-14 rounded-xl bg-[var(--sidebar)] text-[var(--accent)] mb-5 shadow-inner">
            <Package size={28} />
          </div>
          <h2 className="text-2xl font-bold text-slate-800 tracking-tight">System Login</h2>
          <p className="text-[var(--text-muted)] mt-2 text-[14px] font-medium leading-relaxed">Secure Inventory Management v2.0</p>
        </div>
        
        <form onSubmit={handleLogin} className="p-10 space-y-6">
          <div className="space-y-2">
            <label className="text-[12px] uppercase tracking-widest font-bold text-slate-500">Corporate Email</label>
            <input 
              type="email" 
              className="w-full h-11 px-4 text-base rounded-lg border border-slate-200 bg-slate-50/50"
              value={email} 
              onChange={e => setEmail(e.target.value)} 
              required 
              placeholder="admin@warehouse.com" 
            />
          </div>
          
          <div className="space-y-2">
            <label className="text-[12px] uppercase tracking-widest font-bold text-slate-500">Access Key</label>
            <input 
              type="password" 
              className="w-full h-11 px-4 text-base rounded-lg border border-slate-200 bg-slate-50/50"
              value={password} 
              onChange={e => setPassword(e.target.value)} 
              required 
              placeholder="••••••••" 
            />
          </div>
          
          <button type="submit" disabled={loading} className="btn-primary w-full h-12 text-base font-bold rounded-lg transition-all hover:shadow-lg hover:bg-slate-800 active:scale-[0.98]">
            {loading ? 'Authenticating...' : 'Authorize Access'}
          </button>
        </form>
        
        <div className="pb-10 px-10 text-center">
          <Link to="/register" className="text-[14px] text-slate-500 hover:text-[var(--sidebar)] font-semibold border-b border-dashed border-slate-300 hover:border-[var(--sidebar)] transition-all">
            Request Access Credentials
          </Link>
        </div>
      </motion.div>
    </div>
  );
}

function Register({ onLogin }: { onLogin: (user: User) => void }) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [role, setRole] = useState('admin');
  const navigate = useNavigate();

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await fetch('/user/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password, role })
      });
      if (!res.ok) {
        const data = await res.json();
        throw new Error(data.error || data.message || 'Ошибка регистрации');
      }
      alert('Registration request submitted successfully');
      navigate('/login');
    } catch (err: any) {
      alert(err.message);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center p-6 bg-[var(--bg)]">
      <motion.div 
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        className="w-full max-w-[400px] bg-white rounded-2xl shadow-[0_20px_50px_-10px_rgba(15,23,42,0.1)] border border-[var(--border)] overflow-hidden"
      >
        <div className="bg-[#F8FAFC] px-10 py-10 border-b border-[var(--border)] text-center">
          <div className="inline-flex items-center justify-center w-14 h-14 rounded-xl bg-blue-600 text-white mb-5 shadow-lg">
            <Plus size={28} />
          </div>
          <h2 className="text-2xl font-bold text-slate-800 tracking-tight">New Enrollment</h2>
          <p className="text-[var(--text-muted)] mt-2 text-[14px] font-medium leading-relaxed">Register new identity in the database</p>
        </div>
        
        <form onSubmit={handleRegister} className="p-10 space-y-6">
          <div className="space-y-2">
            <label className="text-[12px] uppercase tracking-widest font-bold text-slate-500">Email Address</label>
            <input 
              type="email" 
              className="w-full h-11 px-4 text-base rounded-lg border border-slate-200 bg-slate-50/50"
              value={email} 
              onChange={e => setEmail(e.target.value)} 
              required 
              placeholder="admin@warehouse.com"
            />
          </div>
          
          <div className="space-y-2">
            <label className="text-[12px] uppercase tracking-widest font-bold text-slate-500">Password</label>
            <input 
              type="password" 
              className="w-full h-11 px-4 text-base rounded-lg border border-slate-200 bg-slate-50/50"
              value={password} 
              onChange={e => setPassword(e.target.value)} 
              required 
              placeholder="••••••••"
            />
          </div>
          
          <div className="space-y-2">
            <label className="text-[12px] uppercase tracking-widest font-bold text-slate-500">System Role</label>
            <div className="relative">
              <select 
                value={role} 
                onChange={e => setRole(e.target.value)} 
                className="w-full h-11 px-4 text-base appearance-none bg-slate-50/50 border border-slate-200 rounded-lg"
                required
              >
                <option value="admin">Administrator (Global Access)</option>
                <option value="dispatcher">Dispatcher (Manager Access)</option>
                <option value="viewer">Viewer (Read-Only Access)</option>
              </select>
              <div className="absolute right-3 top-1/2 -translate-y-1/2 pointer-events-none text-slate-400">
                <Filter size={14} />
              </div>
            </div>
          </div>
          
          <button type="submit" className="btn-primary w-full h-12 text-base font-bold rounded-lg transition-all hover:shadow-lg hover:bg-slate-800 active:scale-[0.98]">
            Complete Enrollment
          </button>
        </form>
        
        <div className="pb-10 px-10 text-center">
          <Link to="/login" className="text-[14px] text-slate-500 hover:text-[var(--sidebar)] font-semibold border-b border-dashed border-slate-300 hover:border-[var(--sidebar)] transition-all">
            Back to Secure Login
          </Link>
        </div>
      </motion.div>
    </div>
  );
}

function Dashboard({ user }: { user: User }) {
  const [items, setItems] = useState<Item[]>([]);
  const [selectedItem, setSelectedItem] = useState<Item | null>(null);
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [history, setHistory] = useState<HistoryEntry[]>([]);
  const [historyItemId, setHistoryItemId] = useState<number | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const isAdminOrDispatcher = user.roles.some(r => r === 'admin' || r === 'dispatcher');

  const getRolePath = () => {
    if (user.roles.includes('admin')) return '/admin';
    if (user.roles.includes('dispatcher')) return '/dispatcher';
    return '/viewer';
  };

  const loadItems = async () => {
    try {
      const res = await fetchWithAuth(`${getRolePath()}/items`);
      const data = await res.json();
      if (Array.isArray(data)) {
        setItems(data);
      } else {
        console.warn("Expected array of items, but got:", data);
        setItems([]);
      }
    } catch (err: any) {
      console.error("Failed to load items:", err.message);
      setItems([]);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    loadItems();
  }, []);

  const handleSaveItem = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedItem) return;

    const isEdit = !!selectedItem.id && selectedItem.id !== 0;
    const basePath = getRolePath();
    const url = isEdit ? `${basePath}/items/update/${selectedItem.id}` : `${basePath}/items/create`;
    const method = isEdit ? 'PUT' : 'POST';

    // Очищаем данные перед отправкой, чтобы бэкенд не ругался на пустые даты и ID
    const { id, created_at, updated_at, ...cleanItem } = selectedItem;
    const payload = isEdit ? { ...cleanItem, id } : cleanItem;

    try {
      const res = await fetchWithAuth(url, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });
      if (!res.ok) throw new Error('Ошибка сохранения');
      setIsFormOpen(false);
      loadItems();
    } catch (err: any) {
      alert(err.message);
    }
  };

  const handleDeleteItem = async (id: number) => {
    if (!confirm('Вы уверены, что хотите удалить этот товар?')) return;
    try {
      const res = await fetchWithAuth(`${getRolePath()}/items/delete/${id}`, { method: 'DELETE' });
      if (!res.ok) throw new Error('Ошибка удаления');
      loadItems();
    } catch (err: any) {
      alert(err.message);
    }
  };

  const loadHistory = async (id: number) => {
    setHistoryItemId(id);
    try {
      const res = await fetchWithAuth(`${getRolePath()}/items/history/${id}`);
      const data = await res.json();
      setHistory(data);
      // Скролл к блоку истории
      document.getElementById('history-section')?.scrollIntoView({ behavior: 'smooth' });
    } catch (err: any) {
      console.error(err.message);
    }
  };

  const exportCSV = () => {
    if (!history.length) return;
    const headers = ['Версия', 'Пользователь', 'Дата', 'Описание'];
    const rows = history.map(h => [h.version, h.changed_by_user, new Date(h.changed_at).toLocaleString(), h.change_description]);
    const csvContent = [headers, ...rows].map(e => e.join(',')).join('\n');
    const blob = new Blob([csvContent], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `history_item_${historyItemId}.csv`;
    a.click();
    window.URL.revokeObjectURL(url);
  };

  return (
    <div className="space-y-8 max-w-6xl mx-auto">
      <motion.div 
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        className="flex flex-col sm:flex-row sm:items-center justify-between gap-4"
      >
        <div>
          <h1 className="text-xl font-bold text-slate-800">Inventory Items</h1>
          <p className="text-slate-500 text-xs font-medium">Viewing real-time stock levels and audit logs</p>
        </div>
        {isAdminOrDispatcher && (
          <button 
            onClick={() => {
              setSelectedItem({ id: 0, name: '', description: '', price: 0, stock: 0, created_at: '', updated_at: '' });
              setIsFormOpen(true);
            }} 
            className="btn btn-primary gap-2"
          >
            <Plus size={16} /> Create New Item
          </button>
        )}
      </motion.div>

      {/* Main Table Container */}
      <div className="card-container">
        <div className="card-header">
          <span className="card-title">Stock Overview</span>
          <span className="text-[11px] text-[var(--text-muted)] font-medium uppercase tracking-[0.02em]">● Active Inventory</span>
        </div>
        <div className="overflow-x-auto">
          <table>
            <thead>
              <tr>
                <th className="w-16">ID</th>
                <th>Name</th>
                <th>Description</th>
                <th className="text-right">Price</th>
                <th className="text-center">Stock</th>
                <th className="text-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {isLoading ? (
                <tr><td colSpan={6} className="text-center py-20 text-slate-400 font-medium">Fetching items...</td></tr>
              ) : !Array.isArray(items) || items.length === 0 ? (
                <tr><td colSpan={6} className="text-center py-20 text-slate-400 font-medium">No items found in database or error loading data.</td></tr>
              ) : (
                items.map(item => (
                  <tr key={item.id}>
                    <td className="font-mono text-[11px] tabular-nums text-slate-400">{item.id}</td>
                    <td className="font-semibold text-slate-800">{item.name}</td>
                    <td className="max-w-xs truncate text-[13px] text-slate-500" title={item.description}>{item.description}</td>
                    <td className="tabular-nums text-right font-medium">${item.price.toFixed(2)}</td>
                    <td className="text-center">
                      <span className={cn(
                        "inline-block px-2 py-0.5 rounded text-[11px] font-bold uppercase tracking-wider",
                        item.stock > 10 ? "bg-emerald-50 text-emerald-600 border border-emerald-100" : 
                        item.stock > 0 ? "bg-amber-50 text-amber-600 border border-amber-100" : "bg-red-50 text-red-600 border border-red-100"
                      )}>
                        {item.stock} Unit{item.stock !== 1 ? 's' : ''}
                      </span>
                    </td>
                    <td className="text-right">
                      <div className="inline-flex items-center gap-1">
                        {isAdminOrDispatcher && (
                          <>
                            <button 
                              onClick={() => { setSelectedItem(item); setIsFormOpen(true); }}
                              className="p-1.5 text-slate-400 hover:text-blue-600 hover:bg-blue-50 rounded transition-colors"
                              title="Edit"
                            >
                              <Edit size={14} />
                            </button>
                            <button 
                              onClick={() => handleDeleteItem(item.id)}
                              className="p-1.5 text-slate-400 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
                              title="Delete"
                            >
                              <Trash2 size={14} />
                            </button>
                          </>
                        )}
                        <button 
                          onClick={() => loadHistory(item.id)}
                          className="p-1.5 text-slate-400 hover:text-emerald-500 hover:bg-emerald-50 rounded transition-colors"
                          title="History"
                        >
                          <History size={14} />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Item Form Modal */}
      <AnimatePresence>
        {isFormOpen && selectedItem && (
          <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/40 backdrop-blur-sm">
            <motion.div 
              initial={{ scale: 0.98, opacity: 0 }}
              animate={{ scale: 1, opacity: 1 }}
              exit={{ scale: 0.98, opacity: 0 }}
              className="w-full max-w-lg card-container"
            >
              <div className="card-header">
                <span className="card-title">{selectedItem.id ? 'Modify Existing Item' : 'Register New Item'}</span>
                <button onClick={() => setIsFormOpen(false)} className="text-slate-400 hover:text-slate-600 h-8 w-8 flex items-center justify-center rounded-full hover:bg-slate-100 transition-colors">
                  <X size={18} />
                </button>
              </div>
              
              <form onSubmit={handleSaveItem} className="p-6 space-y-5">
                <div>
                  <label>Item Name</label>
                  <input 
                    type="text" 
                    value={selectedItem.name} 
                    onChange={e => setSelectedItem({...selectedItem, name: e.target.value})} 
                    required 
                  />
                </div>
                <div>
                  <label>Technical Description</label>
                  <textarea 
                    className="w-full rounded-md border border-[var(--border)] bg-white px-3 py-2 text-[14px] focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/10 transition-all min-h-[100px]"
                    value={selectedItem.description} 
                    onChange={e => setSelectedItem({...selectedItem, description: e.target.value})} 
                    required 
                  />
                </div>
                <div className="grid grid-cols-2 gap-5">
                  <div>
                    <label>Unit Price ($)</label>
                    <input 
                      type="number" step="0.01" 
                      value={selectedItem.price} 
                      onChange={e => setSelectedItem({...selectedItem, price: parseFloat(e.target.value)})} 
                      required 
                    />
                  </div>
                  <div>
                    <label>In-Stock Quantity</label>
                    <input 
                      type="number" 
                      value={selectedItem.stock} 
                      onChange={e => setSelectedItem({...selectedItem, stock: parseInt(e.target.value)})} 
                      required 
                    />
                  </div>
                </div>
                <div className="flex gap-3 justify-end pt-4">
                  <button type="button" onClick={() => setIsFormOpen(false)} className="btn">Cancel</button>
                  <button type="submit" className="btn btn-primary px-6">Save Changes</button>
                </div>
              </form>
            </motion.div>
          </div>
        )}
      </AnimatePresence>

      {/* History Section */}
      <AnimatePresence>
        {historyItemId && (
          <motion.div 
            id="history-section"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            className="pt-4"
          >
            <div className="card-container">
              <div className="card-header">
                <div className="flex items-center gap-2">
                  <History size={16} className="text-[var(--accent)]" />
                  <span className="card-title">Audit Log: Item #{historyItemId}</span>
                </div>
                <div className="flex gap-2">
                  <button onClick={exportCSV} className="btn h-8 px-3 text-[12px] gap-1.5 flex items-center">
                    <Download size={14} /> Export CSV
                  </button>
                  <button onClick={() => setHistoryItemId(null)} className="h-8 w-8 flex items-center justify-center rounded-full hover:bg-slate-200 transition-colors text-[var(--text-muted)]">
                    <X size={16} />
                  </button>
                </div>
              </div>

              <div className="overflow-x-auto">
                <table className="bg-white">
                  <thead>
                    <tr>
                      <th className="w-20">Rev</th>
                      <th>Authorized By</th>
                      <th className="w-56">Timestamp</th>
                      <th>Action Decription</th>
                    </tr>
                  </thead>
                  <tbody>
                    {history.length === 0 ? (
                      <tr><td colSpan={4} className="text-center py-12 text-slate-400 font-medium italic">No history records available for this entry.</td></tr>
                    ) : (
                      history.map(entry => (
                        <tr key={entry.version}>
                          <td className="text-center font-bold text-[11px] text-slate-400 tabular-nums">V{entry.version}</td>
                          <td className="font-semibold text-slate-700 text-[13px]">{entry.changed_by_user}</td>
                          <td className="text-[var(--text-muted)] font-mono text-[11px]">{new Date(entry.changed_at).toLocaleString()}</td>
                          <td className="text-[13px] text-slate-600">{entry.change_description}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

// --- Main App Shell ---

export default function App() {
  const [user, setUser] = useState<User | null>(null);
  const [isReady, setIsReady] = useState(false);

  useEffect(() => {
    try {
      const token = authService.getToken();
      if (token) {
        if (authService.isTokenExpired(token)) {
          authService.removeToken();
          setUser(null);
        } else {
          const payload = authService.parseJwt(token);
          if (payload) {
            const roles = payload.roles || (payload.role ? [payload.role] : ['viewer']);
            setUser({ email: payload.email || payload.sub || 'User', roles });
          }
        }
      }
    } catch (err) {
      console.error("Initialization error:", err);
      authService.removeToken();
    } finally {
      setIsReady(true);
    }
  }, []);

  const handleLogout = () => {
    authService.removeToken();
    window.location.href = '/login';
  };

  if (!isReady) return null;

  return (
    <Router>
      {user ? (
        <div className="flex h-screen w-full overflow-hidden">
          {/* Sidebar */}
          <aside className="sidebar shrink-0">
            <div className="logo flex items-center gap-3 font-bold text-xl mb-10">
              <div className="logo-icon w-6 h-6 bg-[var(--accent)] border-radius-sm"></div>
              Warehouse
            </div>

            <div className="nav-group mb-8">
              <div className="nav-label">General</div>
              <Link to="/" className="nav-item active">
                <Package size={18} /> Dashboard
              </Link>
            </div>

            <div className="mt-auto">
              <div className="nav-label">User</div>
              <div className="flex items-center gap-3 px-3 py-4 bg-white/5 rounded-lg">
                <div className="w-8 h-8 rounded-full bg-blue-500/20 flex items-center justify-center text-blue-400 font-bold text-xs">
                  {user.email?.[0]?.toUpperCase() || 'U'}
                </div>
                <div className="flex flex-col">
                  <span className="text-sm font-semibold truncate max-w-[120px]">{user.email}</span>
                  <span className="text-[10px] text-[var(--text-muted)] uppercase">{user.roles?.[0] || 'Unknown'}</span>
                </div>
              </div>
              <button 
                onClick={handleLogout}
                className="nav-item w-full mt-2 text-red-400 hover:text-red-300 hover:bg-red-400/10"
              >
                <LogOut size={18} /> Sign Out
              </button>
            </div>
          </aside>

          {/* Main Content Area */}
          <div className="main-content">
            <header className="top-bar">
              <div className="flex gap-2 items-center">
                <span className="font-semibold text-slate-800">Project:</span>
                <span className="text-[var(--text-muted)] font-medium">Legacy-Warehouse-Alpha</span>
              </div>
              <div className="flex gap-3">
              </div>
            </header>

            <main className="workspace">
              <Routes>
                <Route path="/" element={<Dashboard user={user} />} />
                <Route path="*" element={<Navigate to="/" />} />
              </Routes>
            </main>

            <footer className="h-8 bg-white border-t border-[var(--border)] px-8 flex items-center gap-6 text-[11px] text-[var(--text-muted)]">
              <span>WarehouseControl v1.0</span>
              <div className="ml-auto flex gap-4">
                <span className="flex items-center gap-1"><span className="w-2 h-2 rounded-full bg-green-500"></span> System Online</span>
              </div>
            </footer>
          </div>
        </div>
      ) : (
        <div className="bg-slate-50 min-h-screen w-full">
          <Routes>
            <Route path="/login" element={<Login onLogin={setUser} />} />
            <Route path="/register" element={<Register onLogin={setUser} />} />
            <Route path="*" element={<Navigate to="/login" />} />
          </Routes>
        </div>
      )}
    </Router>
  );
}
