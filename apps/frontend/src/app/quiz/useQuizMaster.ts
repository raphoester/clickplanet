import {useEffect} from 'react'
import {QuizMaster} from '../../backends/backend.ts'
import {PlaySound} from '../sound/soundPlayer.ts'
import {useQuiz} from './quizStore.ts'

export function useQuizMaster(master: QuizMaster, countryCode: string, play: PlaySound, disabled = false) {
    useEffect(() => {
        if (disabled) {
            useQuiz.setState({link: undefined, state: {phase: "idle"}})
            return
        }
        useQuiz.setState({link: {master, countryCode, play}})
        return () => useQuiz.setState({link: undefined})
    }, [master, countryCode, play, disabled])

    useEffect(() => disabled ? undefined : master.listenForQuizzes(useQuiz.getState().offer), [master, disabled])
    useEffect(() => disabled ? undefined : master.listenForRewards(useQuiz.getState().rewarded), [master, disabled])
}
