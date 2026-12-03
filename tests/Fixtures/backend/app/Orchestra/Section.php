<?php

namespace Shop\Orchestra;

/**
 * One section of an orchestra, told when to play and when to rest.
 */
final class Section
{
    private bool $muted = false;

    private int $bars = 0;

    public function play(int $bars): self
    {
        $this->bars += $bars;

        return $this;
    }

    public function mute(): self
    {
        $this->muted = true;

        return $this;
    }

    public function heard(): int
    {
        return $this->muted ? 0 : $this->bars;
    }
}
