import {ReactNode} from 'react'
import {BonusReward} from '../../domain/bonus.ts'
import {isFirstWin} from '../../domain/bonusGuide.ts'
import {t} from '../../i18n/page.ts'
import {describeReward} from './describeReward.ts'
import BonusIcon from '@clickplanet/ui/BonusIcon.tsx'
import {useBonus} from './bonusStore.ts'
import {useBonusGuide} from './bonusGuideStore.ts'
import {useEscape} from '@clickplanet/ui/useDialog.ts'
import {usePassingAward} from './usePassingAward.ts'
import './BonusAward.css'

type AwardProps = {
    reward: BonusReward
    onDone: () => void
}

export default function BonusAward() {
    const reward = useBonus((bonus) => bonus.award)
    const dismiss = useBonus((bonus) => bonus.dismissAward)
    const kept = useBonusGuide((bonus) => reward !== undefined && isFirstWin(bonus.guide, reward.kind))
    const markWon = useBonusGuide((bonus) => bonus.markWon)
    if (!reward) return null

    const onDone = () => {
        dismiss()
        markWon(reward.kind)
    }
    return kept
        ? <KeptAward reward={reward} onDone={onDone}/>
        : <PassingAward reward={reward} onDone={onDone}/>
}

function PassingAward({reward, onDone}: AwardProps) {
    usePassingAward(onDone, reward)

    return <AwardCard reward={reward}/>
}

function KeptAward({reward, onDone}: AwardProps) {
    useEscape(onDone)

    return <AwardCard reward={reward} kept>
        <button type="button" className="button button-gold bonus-award-done" onClick={onDone}>{t("bonus.gotIt")}</button>
    </AwardCard>
}

function AwardCard({reward, kept = false, children}: {reward: BonusReward, kept?: boolean, children?: ReactNode}) {
    const {title, detail} = describeReward(reward)
    const className = ["bonus-award", `bonus-award--${reward.kind}`, kept && "bonus-award--kept"].filter(Boolean).join(" ")

    return <div className={className} role="status" aria-live="polite">
        <div className="bonus-award-card panel halftone">
            <span className="bonus-award-box burst" aria-hidden="true"><BonusIcon kind={reward.kind}/></span>
            <strong className="bonus-award-title">{title}</strong>
            {detail && <span className="bonus-award-detail">{detail}</span>}
            {children}
        </div>
    </div>
}
