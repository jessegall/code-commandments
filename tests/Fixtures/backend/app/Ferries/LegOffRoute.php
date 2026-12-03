<?php

namespace Shop\Ferries;

use RuntimeException;

/**
 * A crossing leg that does not run forward along the route.
 */
final class LegOffRoute extends RuntimeException
{
    public static function between(int $from, int $to): self
    {
        return new self("No leg runs from pier {$from} to pier {$to}.");
    }
}
