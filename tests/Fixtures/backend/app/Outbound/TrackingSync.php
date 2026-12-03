<?php

namespace Shop\Outbound;

use Illuminate\Support\Facades\Http;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The tracking a carrier reports for a parcel, read back into the shop.
 */
final class TrackingSync
{
    #[Sinful(SharedRequestMethod::class)]
    #[Sinful(FacadeCall::class)]
    public function latest(string $parcel): string
    {
        $status = Http::get("https://carrier.test/parcels/{$parcel}")->json('status');
        $events = Http::get("https://carrier.test/parcels/{$parcel}/events")->json();

        return $status.' after '.count($events).' events';
    }
}
