# Charging an order nobody filled a customer in for looks customer zero up: one that does not exist.
from django.db import models


class ChargedCustomer(models.Model):
    email = models.CharField(max_length=120)


def charge(order, gateway) -> str:
    # @sin InventedDefault
    customer = ChargedCustomer.objects.get(pk=order.customer_id or 0)
    return gateway.charge(customer, amount=order.total)
