<?php

namespace Shop\Outbound;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The lines a self-service kiosk sends its back office, kept as text in one place.
 */
final class KioskPing
{
    #[Sinful(HandBuiltRequest::class)]
    public function statusLine(): string
    {
        return 'GET /kiosk/status HTTP/1.1';
    }

    #[Righteous(HandBuiltRequest::class)]
    public function statusNote(): string
    {
        return 'GET requests to the kiosk are answered from its cache';
    }
}
