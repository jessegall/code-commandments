// Asks couriers for a quote over HTTP. A refused request answers with a body of its own, so a quote read without
// asking for the status is the courier's error page taken for a price.

interface CourierQuote {
    courier: string
    cents: number
}

export async function quoteFor(parcel: string): Promise<CourierQuote> {
    // @sin UncheckedReply
    const reply = await fetch(`/couriers/quote/${parcel}`)
    const quote: CourierQuote = await reply.json()

    return { courier: quote.courier.trim(), cents: quote.cents }
}

export class QuoteRefused extends Error {
    static forParcel(parcel: string, status: number): QuoteRefused {
        return new QuoteRefused(`No quote for ${parcel}: the courier answered ${status}`)
    }
}

// @fixed UncheckedReply
export async function checkedQuoteFor(parcel: string): Promise<CourierQuote> {
    const reply = await fetch(`/couriers/quote/${parcel}`)
    if (!reply.ok) {
        throw QuoteRefused.forParcel(parcel, reply.status)
    }

    return reply.json()
}
