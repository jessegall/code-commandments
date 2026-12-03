<?php

namespace Shop\Greenhouse;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The climate of one greenhouse: how warm it is kept and when its vents open.
 */
final class GreenhouseClimate
{
    private int $nightCelsius = 12;

    private int $ventHour = 10;

    #[Sinful(NameRepeatsContext::class)]
    public function keepWarm(int $greenhouseNightCelsius): void
    {
        $this->nightCelsius = $greenhouseNightCelsius;
    }

    #[Fixed(NameRepeatsContext::class)]
    public function keepWarmAt(int $nightCelsius): void
    {
        $this->nightCelsius = $nightCelsius;
    }

    #[Righteous(NameRepeatsContext::class)]
    public function ventAt(int $greenhouseVentHour, int $ventHour): int
    {
        $this->ventHour = max($greenhouseVentHour, $ventHour);

        return $this->ventHour - $this->nightCelsius;
    }
}
