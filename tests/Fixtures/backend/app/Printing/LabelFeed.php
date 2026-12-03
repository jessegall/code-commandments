<?php

namespace Shop\Printing;

/**
 * A printer that takes shipping labels, one at a time or in a run.
 */
interface LabelFeed
{
    public function wake(): void;

    public function single(): void;

    public function batch(int $copies): void;

    public function duplex(int $copies): void;
}
