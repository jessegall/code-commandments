<?php

namespace Shop\Loyalty;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The perks a loyalty tier unlocks, each named by its code.
 */
final class PerkCatalogue
{
    /**
     * @param  list<string>  $codes
     */
    public function __construct(private readonly array $codes) {}

    #[Sinful(NestedClosure::class)]
    public function matcherFor(string $tier): callable
    {
        return static fn (array $wanted): array => array_filter($wanted, fn (string $code): bool => str_starts_with($code, $tier));
    }

    #[Sinful(NestedClosure::class)]
    public function offers(string $code): bool
    {
        return $code !== '' && array_any($this->codes, fn (string $known): bool => $known === $code);
    }

    #[Fixed(NestedClosure::class)]
    public function lists(string $code): bool
    {
        return $code !== '' && $this->knows($code);
    }

    #[Righteous(NestedClosure::class)]
    public function upperCodes(): array
    {
        return array_map(static fn (string $code): string => strtoupper($code), $this->codes);
    }

    private function knows(string $code): bool
    {
        return in_array($code, $this->codes, true);
    }
}
