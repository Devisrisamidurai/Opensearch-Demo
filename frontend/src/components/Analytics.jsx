import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  CartesianGrid,
} from 'recharts'

function toChartData(mapObj) {
  return Object.entries(mapObj || {})
    .map(([name, value]) => ({ name, value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 8)
}

export default function Analytics({ data }) {
  if (!data) return <aside className="panel"><div className="loading">Loading analytics...</div></aside>

  const languages = toChartData(data.top_languages)
  const topics = toChartData(data.top_topics)

  return (
    <aside className="panel">
      <h3>Analytics</h3>

      <div className="chart-block">
        <h4>Repository Count</h4>
        <div className="stat-value">{data.repository_count?.toLocaleString()}</div>
      </div>

      <div className="chart-block">
        <h4>Top Languages</h4>
        <ResponsiveContainer width="100%" height={180}>
          <BarChart data={languages} layout="vertical" margin={{ left: 10, right: 10 }}>
            <CartesianGrid strokeDasharray="3 3" stroke="#2a3558" />
            <XAxis type="number" stroke="#9aa8c7" />
            <YAxis type="category" dataKey="name" width={70} stroke="#9aa8c7" tick={{ fontSize: 11 }} />
            <Tooltip />
            <Bar dataKey="value" fill="#4f8cff" radius={[0, 4, 4, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>

      <div className="chart-block">
        <h4>Top Topics</h4>
        <ResponsiveContainer width="100%" height={200}>
          <BarChart data={topics}>
            <CartesianGrid strokeDasharray="3 3" stroke="#2a3558" />
            <XAxis dataKey="name" stroke="#9aa8c7" tick={{ fontSize: 10 }} interval={0} angle={-25} textAnchor="end" height={60} />
            <YAxis stroke="#9aa8c7" />
            <Tooltip />
            <Bar dataKey="value" fill="#22c55e" radius={[4, 4, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>

      <div className="chart-block">
        <h4>Most Starred</h4>
        <div className="results-grid">
          {(data.most_starred || []).slice(0, 3).map((repo) => (
            <div key={repo.id || repo.name} className="repo-card" style={{ padding: '10px' }}>
              <strong style={{ fontSize: '0.85rem' }}>{repo.name}</strong>
              <div className="repo-meta" style={{ marginTop: '6px' }}>
                <span>⭐ {repo.stars?.toLocaleString()}</span>
              </div>
            </div>
          ))}
        </div>
      </div>
    </aside>
  )
}
