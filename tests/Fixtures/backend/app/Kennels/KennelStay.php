<?php

namespace Shop\Kennels;

use Illuminate\Support\Str;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A night a dog stays in the kennel, by its date.
 */
final readonly class StayNight
{
    private function __construct(public string $date) {}

    public static function on(string $date): self
    {
        return new self($date);
    }

    public function after(int $nights): self
    {
        return new self($this->date.'+'.$nights);
    }
}

/**
 * The booking of a dog's stay in the kennel.
 */
final class KennelStay
{
    /**
     * @return array<string, StayNight>
     */
    #[Sinful(RepeatedStaticFactory::class)]
    public function nights(string $arrival, int $length): array
    {
        return [
            'first' => StayNight::on($arrival),
            'last' => StayNight::on($arrival)->after($length),
        ];
    }

    /**
     * @return array{string, string}
     */
    #[Righteous(RepeatedStaticFactory::class)]
    public function tagCodes(): array
    {
        return [Str::random(8), Str::random(8)];
    }

    #[Righteous(RepeatedStaticFactory::class)]
    public function arrivalFor(string $arrival, string $size): StayNight
    {
        return match ($size) {
            'large' => StayNight::on($arrival)->after(1),
            default => StayNight::on($arrival),
        };
    }
}
