import Art from "../art/Art.tsx"
import {t} from "../../i18n/page.ts"
import "./AdminCrown.css"

export default function AdminCrown({size = 18}: {size?: number}) {
    const admin = t("board.admin")
    return <span className="admin-crown" role="img" aria-label={admin} title={admin}>
        <Art name="crown" size={size}/>
    </span>
}
