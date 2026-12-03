<?php

namespace Shop\Expedition;

use Closure;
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

    /**
     * @param  Closure(TourGuide): mixed  $brief
     */
    #[Righteous(FlattenedSubject::class)]
    public function withTourGuide(Closure $brief): self
    {
        $brief($this->guidedBy('en'));

        return $this;
    }

    #[Sinful(FlattenedSubject::class)]
    public function paceTourGuide(int $pace): self
    {
        foreach ($this->stops as $stop) {
            $this->guidedBy($stop)->walk($pace);
        }

        return $this;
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
