export default function Filters({ languages, selectedLanguage, onLanguageChange, minStars, onMinStarsChange }) {
  return (
    <aside className="panel">
      <h3>Filters</h3>

      <div className="filter-group">
        <label>Minimum Stars</label>
        <input
          type="number"
          min="0"
          step="100"
          value={minStars}
          onChange={(e) => onMinStarsChange(Number(e.target.value) || 0)}
          placeholder="e.g. 500"
        />
      </div>

      <div className="filter-group">
        <label>Language</label>
        <div className="language-list">
          <button
            className={`language-btn ${selectedLanguage === '' ? 'active' : ''}`}
            onClick={() => onLanguageChange('')}
          >
            All languages
          </button>
          {languages.map((lang) => (
            <button
              key={lang}
              className={`language-btn ${selectedLanguage === lang ? 'active' : ''}`}
              onClick={() => onLanguageChange(lang)}
            >
              {lang}
            </button>
          ))}
        </div>
      </div>
    </aside>
  )
}
