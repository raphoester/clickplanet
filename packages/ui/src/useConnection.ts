import {useEffect, useState} from 'react'
import type {Connection, ConnectionSource} from '@clickplanet/net/connection.ts'

export function useConnection(source: ConnectionSource): Connection {
    const [connection, setConnection] = useState<Connection>("up")

    useEffect(() => source.watchConnection(setConnection), [source])

    return connection
}
