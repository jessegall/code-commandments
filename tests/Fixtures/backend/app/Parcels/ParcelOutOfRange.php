<?php

namespace Shop\Parcels;

use RuntimeException;

/**
 * A parcel weighed outside what the carrier takes.
 */
final class ParcelOutOfRange extends RuntimeException
{
    public static function weighing(int $grams): self
    {
        return new self("A parcel of {$grams} g is outside what the carrier takes.");
    }
}
