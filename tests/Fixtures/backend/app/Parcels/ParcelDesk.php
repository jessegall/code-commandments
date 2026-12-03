<?php

namespace Shop\Parcels;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A parcel on the dispatch floor, found by its id and labelled before it ships.
 */
final class Parcel extends Model
{
    public static function findLocked(string $id): self
    {
        return static::query()->lockForUpdate()->findOrFail($id);
    }

    public function label(): void {}
}

/**
 * The query a parcel list reads through, keeping only the parcels still on the floor.
 */
final class ParcelQuery extends Builder
{
    #[Righteous(NestedCall::class)]
    public function firstOnFloor(): ?Parcel
    {
        return $this->onFloor($this->first());
    }

    private function onFloor(?Parcel $parcel): ?Parcel
    {
        return $parcel;
    }
}

/**
 * The desk that labels and ships the parcels it is handed by id.
 */
final class ParcelDesk
{
    #[Sinful(NestedCall::class)]
    public function shipNested(string $id): void
    {
        $this->ship(Parcel::query()->findOrFail($id));
    }

    #[Sinful(NestedCall::class)]
    public function labelIfFound(string $id): void
    {
        Parcel::find($id)?->label();
    }

    #[Sinful(NestedCall::class)]
    public function labelLocked(string $id): void
    {
        Parcel::findLocked($id)->label();
    }

    #[Fixed(NestedCall::class)]
    public function shipBound(string $id): void
    {
        $parcel = Parcel::query()->findOrFail($id);
        $this->ship($parcel);
    }

    #[Righteous(NestedCall::class)]
    public function narrowToOpen(): void
    {
        $this->narrow(Parcel::query()->where('open', true));
    }

    private function ship(Parcel $parcel): void {}

    private function narrow(mixed $query): void {}
}
