import {emailsPage} from "./app/emails/emailsPage.ts"
import {EmailKeyBackend} from "./backends/emails.ts"
import {ConnectEmailKeyBackend, newEmailServiceClient} from "./backends/emailsBackend.ts"
import {FakeEmailsBackend} from "./backends/fakeEmailsBackend.ts"
import {API_BASE_URL} from "./backends/apiAddress.ts"

// The page is English, as the home page and the other plain pages are: its words are in emails.html.
const fake = import.meta.env.DEV && import.meta.env.VITE_FAKE_BACKEND
const backend: EmailKeyBackend = fake
    ? new FakeEmailsBackend()
    : new ConnectEmailKeyBackend(newEmailServiceClient({baseUrl: API_BASE_URL}))

emailsPage(document, new URLSearchParams(location.search).get("k"), backend)
