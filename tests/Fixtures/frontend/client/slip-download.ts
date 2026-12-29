// Fetches the printed slips of a shift, in the promise style the print queue is written in.

export function slipTexts(numbers: number[]): Promise<string[]> {
    return Promise.all(
        numbers.map((number) =>
            // @sin UncheckedReply
            fetch(`/slips/${number}.txt`).then((slip) => slip.text()),
        ),
    )
}
