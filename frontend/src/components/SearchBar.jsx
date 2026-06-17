import { useEffect, useState } from 'react'
import { suggestRepos } from '../api'

export default function SearchBar({ query, onQueryChange, onSearch, demoQueries }) {
  const [suggestions, setSuggestions] = useState([])

  useEffect(() => {
    if (!query || query.length < 2) {
      setSuggestions([])
      return
    }

    const timer = setTimeout(async () => {
      try {
        const data = await suggestRepos(query)
        setSuggestions(data.suggestions || [])
      } catch {
        setSuggestions([])
      }
    }, 250)

    return () => clearTimeout(timer)
  }, [query])

  return (
    <section className="search-section">
      <div className="search-row">
        <input
          className="search-input"
          placeholder="Search GitHub repositories... (e.g. golang authentication)"
          value={query}
          onChange={(e) => onQueryChange(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && onSearch()}
        />
        <button className="search-btn" onClick={onSearch}>
          Search
        </button>
      </div>

      {suggestions.length > 0 && (
        <div className="suggestions">
          {suggestions.map((item) => (
            <button
              key={item}
              className="suggestion-item"
              onClick={() => {
                onQueryChange(item)
                onSearch(item)
              }}
            >
              {item}
            </button>
          ))}
        </div>
      )}

      <div className="demo-queries">
        {demoQueries.map((q) => (
          <button key={q} className="demo-chip" onClick={() => onSearch(q)}>
            {q}
          </button>
        ))}
      </div>
    </section>
  )
}
