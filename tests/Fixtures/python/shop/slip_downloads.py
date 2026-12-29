"""Collects the printed slips of a shift."""

import requests


def slip_texts(numbers: list[int]) -> dict[int, str]:
    # @sin UncheckedReply
    return {number: requests.get(f"https://print.test/slips/{number}.txt", timeout=5).text for number in numbers}


def slip_reply(number: int) -> requests.Response:
    # @righteous UncheckedReply
    reply = requests.get(f"https://print.test/slips/{number}", timeout=5)

    return reply
