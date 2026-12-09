import {CSSProperties, FormEvent, KeyboardEvent, ReactNode, useEffect, useLayoutEffect, useRef, useState} from "react";
import {CloseIcon} from "../icons.tsx";
import {useEscape} from "../useEscape.ts";
import {countRunes} from "./chatLog.ts";
import "./chat.css"

// The composer's words, in the page's language.
export type ChatComposerWords = {
    message: string
    placeholder: string
    send: string
    cancelReply: string
    // The GIF button's word and its name, with a picker.
    gif?: string
    gifs?: string
    // How many runes are left, as the page writes a number.
    left: (count: number) => string
}

// The message being answered, over the box.
export type ChatReplying = {
    // A new one each time Reply is pressed: the box takes the focus again.
    to: unknown
    quote: ReactNode
    style?: CSSProperties
    onCancel: () => void
}

export type ChatComposerProps = {
    // The server's bound on a message, in runes.
    maxLength: number
    words: ChatComposerWords
    // Under whose name the message goes, under the box.
    identity?: {text: string, hint?: string}
    // Why the last message was refused.
    notice?: string
    replying?: ChatReplying
    onSend: (text: string) => Promise<boolean>
    // The game's GIFs, over the box: the button shows with it.
    gifPicker?: (close: () => void) => ReactNode
}

const COUNTER_SHOWS_UNDER = 40

export default function ChatComposer(props: ChatComposerProps) {
    const [text, setText] = useState("")
    const [picking, setPicking] = useState(false)
    const box = useRef<HTMLTextAreaElement>(null)
    const {words, maxLength, replying, identity} = props

    useLayoutEffect(() => {
        const field = box.current
        if (!field) return
        field.style.height = "auto"
        field.style.height = `${field.scrollHeight + field.offsetHeight - field.clientHeight}px`
    }, [text])

    const replyingTo = replying?.to
    useEffect(() => {
        if (replyingTo !== undefined) box.current?.focus()
    }, [replyingTo])

    const submitMessage = async (event: FormEvent) => {
        event.preventDefault()
        const outgoing = text.trim()
        if (outgoing === "" || countRunes(outgoing) > maxLength) return

        setText("")
        if (!await props.onSend(outgoing)) {
            setText(current => current === "" ? outgoing : current)
        }
    }

    // The server drops line breaks, so Enter always sends.
    const sendOnEnter = (event: KeyboardEvent<HTMLTextAreaElement>) => {
        if (event.key !== "Enter" || event.nativeEvent.isComposing) return
        event.preventDefault()
        event.currentTarget.form?.requestSubmit()
    }

    const length = countRunes(text.trim())

    return <form className="chat-composer" onSubmit={submitMessage}>
        {replying && <Replying replying={replying} cancel={words.cancelReply}/>}

        {picking && props.gifPicker?.(() => setPicking(false))}

        <div className="chat-composer-row">
            <textarea className="field chat-input"
                      ref={box}
                      rows={1}
                      value={text}
                      autoComplete="off"
                      aria-label={words.message}
                      placeholder={words.placeholder}
                      enterKeyHint="send"
                      onKeyDown={sendOnEnter}
                      onChange={e => setText(e.target.value.replace(/[\r\n]+/g, " "))}/>
            {props.gifPicker && <button type="button"
                                        className="button button-mini button-secondary chat-gif"
                                        aria-label={words.gifs}
                                        aria-expanded={picking}
                                        onClick={() => setPicking(open => !open)}>
                {words.gif}
            </button>}
            <button type="submit"
                    className="button button-mini button-action chat-send"
                    disabled={length === 0 || length > maxLength}>
                {words.send}
            </button>
        </div>

        <div className="chat-composer-foot">
            {identity && <span className="menu-label chat-identity" title={identity.hint}>{identity.text}</span>}
            {length >= maxLength - COUNTER_SHOWS_UNDER &&
                <span className={length > maxLength ? "menu-label chat-counter-over" : "menu-label"}>
                    {words.left(maxLength - length)}
                </span>}
        </div>

        {props.notice !== undefined && <p className="chat-notice" role="alert">{props.notice}</p>}
    </form>
}

function Replying({replying, cancel}: {replying: ChatReplying, cancel: string}) {
    useEscape(replying.onCancel)

    return <div className="chat-replying" style={replying.style}>
        <span className="chat-replying-quote">{replying.quote}</span>
        <button type="button"
                className="chat-replying-cancel"
                aria-label={cancel}
                title={cancel}
                onClick={replying.onCancel}>
            <CloseIcon size={14}/>
        </button>
    </div>
}
