import "@clickplanet/net/diag.ts"
import {StrictMode} from "react"
import {createRoot} from "react-dom/client"
import "./index.css"
import {App} from "./app/App.tsx"
import {connectBackends} from "./backends/backends.ts"

const backends = connectBackends()

createRoot(document.getElementById("root")!).render(
    <StrictMode>
        <App backends={backends}/>
    </StrictMode>,
)
