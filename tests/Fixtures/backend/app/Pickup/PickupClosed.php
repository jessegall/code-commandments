<?php

namespace Shop\Pickup;

use RuntimeException;

/**
 * The pickup counter is closed.
 */
final class PickupClosed extends RuntimeException
{
    public static function now(): self
    {
        return new self('The pickup counter is closed.');
    }
}
