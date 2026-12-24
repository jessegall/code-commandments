# Sending the receipt: an order without an email is looked up as "", one call deeper, so the failure lands far
# from here. Below it, the FIX: the missing case is decided where it is known.
from django.db import models


class ReceiptAddress(models.Model):
    email = models.CharField(max_length=120)


# @fixed InventedDefault
class NoEmail(LookupError):
    @classmethod
    def on(cls, order) -> "NoEmail":
        return cls(f"order {order.number} has no email to send the receipt to")


def address_of(email: str) -> ReceiptAddress | None:
    return ReceiptAddress.objects.filter(email=email).first()


def send_receipt(order, mailer) -> None:
    # @sin InventedDefault
    mailer.send(address_of(order.email or ""), subject=f"Receipt {order.number}")


# @fixed InventedDefault
def mail_receipt(order, mailer) -> None:
    if order.email is None:
        raise NoEmail.on(order)
    mailer.send(address_of(order.email), subject=f"Receipt {order.number}")
