# Exporting product rows from a loose payload: a missing SKU is looked up as a blank one, and the row it finds
# belongs to no product anyone asked for.
from django.db import models


class ExportedProduct(models.Model):
    sku = models.CharField(max_length=40)


# @sin DictBag
def export_row(writer, payload: dict) -> None:
    # @sin InventedDefault
    product = ExportedProduct.objects.filter(sku=str(payload["sku"]) if payload["sku"] else "").first()
    writer.writerow([product, payload["name"], payload["price"]])
