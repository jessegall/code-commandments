<?php

namespace Shop\Lockers;

use Illuminate\Database\Eloquent\Model;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A parcel size no locker of a bay takes.
 */
final class LockerSizeUnknown extends \UnexpectedValueException
{
    public static function for(string $size): self
    {
        return new self(sprintf('No locker takes a %s parcel.', $size));
    }
}

/**
 * A bay of lockers at a depot, sized for the parcels it takes.
 */
final class LockerBay extends Model
{
    #[Sinful(ModelThrowsOutsideAssert::class)]
    public function slotsFor(string $size): int
    {
        return match ($size) {
            'small' => (int) $this->getAttribute('small_slots'),
            'large' => (int) $this->getAttribute('large_slots'),
            default => throw LockerSizeUnknown::for($size),
        };
    }
}
