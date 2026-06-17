const API_BASE = import.meta.env.VITE_API_URL || '/api'

export async function searchRepos(params) {
  const query = new URLSearchParams(params)
  const res = await fetch(`${API_BASE}/search?${query}`)
  if (!res.ok) throw new Error('Search failed')
  return res.json()
}

export async function semanticSearchRepos(params) {
  const query = new URLSearchParams(params)
  const res = await fetch(`${API_BASE}/search/semantic?${query}`)
  if (!res.ok) throw new Error('Semantic search failed')
  return res.json()
}

export async function suggestRepos(q) {
  const res = await fetch(`${API_BASE}/suggest?q=${encodeURIComponent(q)}`)
  if (!res.ok) throw new Error('Suggest failed')
  return res.json()
}

export async function fetchAnalytics() {
  const res = await fetch(`${API_BASE}/analytics`)
  if (!res.ok) throw new Error('Analytics failed')
  return res.json()
}

export async function explainScore(id, q) {
  const res = await fetch(`${API_BASE}/explain?id=${encodeURIComponent(id)}&q=${encodeURIComponent(q)}`)
  if (!res.ok) throw new Error('Explain failed')
  return res.json()
}
