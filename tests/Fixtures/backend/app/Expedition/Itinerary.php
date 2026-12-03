<?php

namespace Shop\Expedition;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The stops of an expedition in the order it visits them.
 */
final class Itinerary
{
    /**
     * @param  list<string>  $stops
     */
    public function __construct(private array $stops = []) {}

    public function stop(string $place): self
    {
        $this->stops[] = $place;

        return $this;
    }

    #[Righteous(ChainSwitch::class)]
    public function without(string $place): self
    {
        return new self(array_values(array_diff($this->stops, [$place])));
    }

    #[Sinful(ChainSwitch::class)]
    public function guidedBy(string $language): TourGuide
    {
        $guide = new TourGuide();

        foreach ($this->stops as $stop) {
            $guide->walk(strlen($stop));
        }

        return $guide->speak($language);
    }
}
