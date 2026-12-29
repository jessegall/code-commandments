"""Asks a courier for its prices over HTTP."""

import requests


class QuoteRefused(Exception):
    @classmethod
    def with_status(cls, status: int) -> "QuoteRefused":
        return cls(f"The courier answered {status}")


def quoted_cents(parcel: str) -> int:
    # @sin UncheckedReply
    reply = requests.get(f"https://courier.test/quote/{parcel}", timeout=5)
    quote = reply.json()

    return int(quote["cents"])


# @fixed UncheckedReply
def checked_cents(parcel: str) -> int:
    reply = requests.get(f"https://courier.test/quote/{parcel}", timeout=5)
    if not reply.ok:
        raise QuoteRefused.with_status(reply.status_code)

    return int(reply.json()["cents"])
