"""Saves the photo of each shelf beside its plan."""

from pathlib import Path

import requests


class ShelfPhotos:
    def __init__(self, folder: Path) -> None:
        self.folder = folder

    def save(self, shelf: int) -> Path:
        target = self.folder / f"{shelf}.jpg"
        with target.open("wb") as photo:
            # @sin UncheckedReply
            answered = requests.post("https://camera.test/shoot", json={"shelf": shelf}, stream=True, timeout=30)
            for part in answered.iter_content(8192):
                photo.write(part)

        return target
