<?php

namespace Shop\Till;

use RuntimeException;

/**
 * A till was asked to take a payment after it closed for the night.
 */
final class TillClosed extends RuntimeException
{
    public static function at(int $hour): self
    {
        return new self("The till closed at {$hour}.");
    }
}
