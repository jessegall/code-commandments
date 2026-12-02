<?php

namespace Shop\Kiosk;

use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Data;

/**
 * A kiosk session handed to the screen, with the screen's timeout read from the session's own clock.
 */
final class KioskSessionData extends Data
{
    #[Sinful(ReadonlyDataBodyProperty::class)]
    protected readonly int $timeoutSeconds;

    public function __construct(
        public readonly string $kioskId,
        public readonly int $openedAt,
    ) {}

    public function isExpired(int $now): bool
    {
        return $now >= $this->openedAt + $this->timeoutSeconds;
    }

    /**
     * @return list<int>
     */
    public function warningsAt(): array
    {
        $warnings = [];
        for ($left = 60; $left > 0; $left -= 20) {
            $warnings[] = $this->openedAt + $this->timeoutSeconds - $left;
        }

        return $warnings;
    }
}
