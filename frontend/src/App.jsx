import { useCallback, useEffect, useState } from 'react'
import SearchBar from './components/SearchBar'
import SearchResults from './components/SearchResults'
import Filters from './components/Filters'
import Analytics from './components/Analytics'
import { searchRepos, semanticSearchRepos, fetchAnalytics } from './api'

const DEMO_QUERIES = [
  'golang authentication',
  'docker monitoring',
  'react dashboard',
  'kubernetes operator',
  'opensearch vector search',
]

export default function App() {
  const [query, setQuery] = useState('')
  const [language, setLanguage] = useState('')
  const [minStars, setMinStars] = useState(0)
  const [compareSemantic, setCompareSemantic] = useState(true)

  const [bm25Results, setBm25Results] = useState([])
  const [semanticResults, setSemanticResults] = useState([])
  const [activeQuery, setActiveQuery] = useState('')
  const [loading, setLoading] = useState(false)
  const [semanticLoading, setSemanticLoading] = useState(false)
  const [error, setError] = useState('')
  const [semanticError, setSemanticError] = useState('')
  const [analytics, setAnalytics] = useState(null)

  const loadAnalytics = useCallback(async () => {
    try {
      const data = await fetchAnalytics()
      setAnalytics(data)
    } catch {
      setAnalytics(null)
    }
  }, [])

  useEffect(() => {
    loadAnalytics()
  }, [loadAnalytics])

  useEffect(() => {
    if (activeQuery) {
      runSearch(activeQuery)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [language, minStars])

  const runSearch = async (searchQuery = query) => {
    const q = (searchQuery || '').trim()
    if (!q) return

    setActiveQuery(q)
    setError('')
    setSemanticError('')
    setLoading(true)
    if (compareSemantic) setSemanticLoading(true)

    const params = { q }
    if (language) params.language = language
    if (minStars > 0) params.minStars = String(minStars)

    try {
      const data = await searchRepos(params)
      setBm25Results(data.results || [])
    } catch (err) {
      setError(err.message)
      setBm25Results([])
    } finally {
      setLoading(false)
    }

    if (compareSemantic) {
      try {
        const data = await semanticSearchRepos(params)
        setSemanticResults(data.results || [])
      } catch (err) {
        setSemanticError(err.message)
        setSemanticResults([])
      } finally {
        setSemanticLoading(false)
      }
    }
  }

  const languages = Object.keys(analytics?.top_languages || {}).sort()

  return (
    <div className="app">
      <header className="header">
        <h1>GitHub Repository Search Engine</h1>
        <p>Powered by OpenSearch — BM25, filters, autocomplete, aggregations & semantic search</p>
      </header>

      <SearchBar
        query={query}
        onQueryChange={setQuery}
        onSearch={runSearch}
        demoQueries={DEMO_QUERIES}
      />

      <div className="layout">
        <Filters
          languages={languages}
          selectedLanguage={language}
          onLanguageChange={setLanguage}
          minStars={minStars}
          onMinStarsChange={setMinStars}
        />

        <main className="panel">
          <div className="results-header">
            <h2>Search Results</h2>
            <label className="toggle-semantic">
              <input
                type="checkbox"
                checked={compareSemantic}
                onChange={(e) => setCompareSemantic(e.target.checked)}
              />
              Compare BM25 vs Semantic
            </label>
          </div>

          {compareSemantic ? (
            <div className="compare-grid">
              <div className="compare-column">
                <SearchResults
                  title="BM25 Keyword Search"
                  results={bm25Results}
                  query={activeQuery}
                  loading={loading}
                  error={error}
                />
              </div>
              <div className="compare-column">
                <SearchResults
                  title="Semantic Search (MiniLM)"
                  results={semanticResults}
                  query={activeQuery}
                  loading={semanticLoading}
                  error={semanticError}
                />
              </div>
            </div>
          ) : (
            <SearchResults
              title="BM25 Keyword Search"
              results={bm25Results}
              query={activeQuery}
              loading={loading}
              error={error}
            />
          )}
        </main>

        <Analytics data={analytics} />
      </div>
    </div>
  )
}
