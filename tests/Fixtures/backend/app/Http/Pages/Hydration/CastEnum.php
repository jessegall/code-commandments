<?php

namespace Shop\Http\Pages\Hydration;

use JesseGall\CodeCommandments\Sins\Backend\Spatie\RedundantNativeCast;
use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Data;

/*
 * N3 scenario 1 — a backed enum reconstructed from a code at an enum slot Spatie auto-casts. Built in a
 * class that also resolves a caption.
 */
#[Fixed(RedundantNativeCast::class)]
final class OrderState extends Data
{
    public function __construct(public readonly FulfilmentState $state, public readonly string $caption) {}
}

final class OrderStateBuilder
{
    #[Sinful(RedundantNativeCast::class)]
    public function fromCode(string $code): OrderState
    {
        return OrderState::from(['state' => FulfilmentState::from($code), 'caption' => $this->captionFor($code)]);
    }

    /**
     * The FIX: the raw code goes straight into the `state` slot — Spatie's native enum cast builds the
     * `FulfilmentState` from it.
     */
    #[Fixed(RedundantNativeCast::class)]
    public function fromRawCode(string $code): OrderState
    {
        return OrderState::from(['state' => $code, 'caption' => $this->captionFor($code)]);
    }

    #[Sinful(TernaryWork::class)]
    private function captionFor(string $code): string
    {
        return $code === '' ? 'Unknown' : ucfirst($code);
    }
}
