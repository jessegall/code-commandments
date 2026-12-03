<?php

namespace Shop\Tasting\Contracts;

/**
 * What a guest noted of a wine at a tasting.
 */
interface TastingNotes
{
    public function scoreOf(string $wine): int;
}
