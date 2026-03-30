import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { Layout } from './components/Layout'
import { Dashboard } from './pages/Dashboard'
import { SessionList } from './pages/SessionList'
import { SessionDetail } from './pages/SessionDetail'
import { ToolAnalysis } from './pages/ToolAnalysis'
import { Logs } from './pages/Logs'
import { Settings } from './pages/Settings'
import { Pricing } from './pages/Pricing'
import { SystemPrompt } from './pages/SystemPrompt'
import { Events } from './pages/Events'

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<Dashboard />} />
          <Route path="sessions" element={<SessionList />} />
          <Route path="sessions/:key" element={<SessionDetail />} />
          <Route path="tools" element={<ToolAnalysis />} />
          <Route path="events" element={<Events />} />
          <Route path="logs" element={<Logs />} />
          <Route path="settings" element={<Settings />} />
          <Route path="pricing" element={<Pricing />} />
          <Route path="system-prompt" element={<SystemPrompt />} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}

export default App
