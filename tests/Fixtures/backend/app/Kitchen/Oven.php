<?php

namespace Shop\Kitchen;

/**
 * The oven a kitchen bakes in, heated and timed one step at a time.
 */
final class Oven
{
    private int $celsius = 0;

    private int $minutes = 0;

    public function heat(int $celsius): self
    {
        $this->celsius = $celsius;

        return $this;
    }

    public function time(int $minutes): self
    {
        $this->minutes = $minutes;

        return $this;
    }

    public function load(): int
    {
        return $this->celsius * $this->minutes;
    }
}
