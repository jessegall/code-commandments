<?php

namespace Shop\Expedition;

/**
 * The guide who leads an expedition, briefed on the language and the pace.
 */
final class TourGuide
{
    private string $language = 'en';

    private int $pace = 4;

    public function speak(string $language): static
    {
        $this->language = $language;

        return $this;
    }

    public function walk(int $pace): static
    {
        $this->pace = $pace;

        return $this;
    }

    public function briefing(): string
    {
        return "{$this->language} at {$this->pace}";
    }
}
