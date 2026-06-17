import { useState } from 'react'
import { explainScore } from '../api'

function RepoCard({ repo, query }) {
  const [explain, setExplain] = useState(null)
  const [loading, setLoading] = useState(false)

  const handleExplain = async () => {
    if (explain) {
      setExplain(null)
      return
    }
    setLoading(true)
    try {
      const data = await explainScore(repo.id, query)
      setExplain(data)
    } catch (err) {
      setExplain({ error: err.message })
    } finally {
      setLoading(false)
    }
  }

  return (
    <article className="repo-card">
      <h4>{repo.name}</h4>
      <p className="repo-desc">{repo.description || 'No description available.'}</p>
      <div className="repo-meta">
        <span>⭐ {repo.stars?.toLocaleString()}</span>
        {repo.language && <span className="badge">{repo.language}</span>}
        {repo.score > 0 && <span>Score: {repo.score.toFixed(2)}</span>}
      </div>
      <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
        <a href={repo.html_url} target="_blank" rel="noreferrer">
          View on GitHub →
        </a>
        <button className="explain-btn" onClick={handleExplain} disabled={loading}>
          {loading ? 'Loading...' : explain ? 'Hide Score' : 'Explain Score'}
        </button>
      </div>
      {explain && (
        <div className="explain-panel">
          {explain.error ? (
            <span>{explain.error}</span>
          ) : (
            <>
              <div><strong>BM25 Score:</strong> {explain.score?.toFixed(4)}</div>
              <div><strong>Matched:</strong> {explain.matched ? 'Yes' : 'No'}</div>
              <pre style={{ margin: '8px 0 0', whiteSpace: 'pre-wrap' }}>
                {JSON.stringify(explain.explanation, null, 2)}
              </pre>
            </>
          )}
        </div>
      )}
    </article>
  )
}

export default function SearchResults({ title, results, query, loading, error }) {
  if (loading) return <div className="loading">Searching...</div>
  if (error) return <div className="error">{error}</div>
  if (!results?.length) return <div className="empty-state">No repositories found.</div>

  return (
    <div>
      <div className="results-header">
        <h2>{title}</h2>
      </div>
      <div className="results-grid">
        {results.map((repo) => (
          <RepoCard key={repo.id} repo={repo} query={query} />
        ))}
      </div>
    </div>
  )
}
