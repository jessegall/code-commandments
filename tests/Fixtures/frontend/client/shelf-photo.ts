// Shows the photo of a shelf, and hands replies on to whoever knows what a refusal means there.

export async function shelfPhotoUrl(shelf: number): Promise<string> {
    // @sin UncheckedReply
    return URL.createObjectURL(await (await fetch(`/shelves/${shelf}/photo`, { cache: 'no-store' })).blob())
}

// The caller gets the reply itself, status and all.
export async function shelfReply(shelf: number): Promise<Response> {
    // @righteous UncheckedReply
    const reply = await fetch(`/shelves/${shelf}`)

    return reply
}

// The body says itself whether there is a token, and it is asked before it is used.
export async function shelfToken(shelf: number): Promise<string | undefined> {
    // @righteous UncheckedReply
    const reply = await fetch(`/shelves/${shelf}/token`, { method: 'POST' })
    const answer = await reply.json()
    if (!answer.token) {
        return undefined
    }

    return answer.token
}

// What the board answers is checked as a whole before a part of it is used.
export async function shelfNote(shelf: number, assertAccepted: (answer: unknown) => void): Promise<string> {
    // @righteous UncheckedReply
    const answer = await (await fetch(`/shelves/${shelf}/note`)).json()
    assertAccepted(answer)

    return answer.note
}

// The refusal is a field of the body, unpacked and asked for.
export async function shelfWidth(shelf: number): Promise<number | undefined> {
    // @righteous UncheckedReply
    const { width, refusal } = await (await fetch(`/shelves/${shelf}/width`)).json()

    return refusal ? undefined : width
}
