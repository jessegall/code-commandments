# A voucher guard whose command to reject a code reads as a narration of it. Beside it, a refusal that never
# returns: it answers nothing and orders nothing, so its name says what happens.
from typing import NoReturn


class VoucherRefused(Exception):
    @classmethod
    def for_code(cls, code: str) -> "VoucherRefused":
        return cls(f"voucher {code} is refused")


class VoucherGuard:
    def __init__(self, blocked: set[str]) -> None:
        self.blocked = blocked

    # @sin NarratedCommand
    def rejects(self, code: str) -> None:
        self.blocked.add(code)

    # @righteous NarratedCommand
    def fails_on(self, code: str) -> NoReturn:
        raise VoucherRefused.for_code(code)
