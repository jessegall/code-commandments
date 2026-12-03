<?php

namespace Shop\Labels;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use RuntimeException;

/**
 * A sticker a parcel carries, printed with its code and the depot it goes to.
 */
final class ParcelSticker
{
    public function __construct(
        public readonly string $code,
        public readonly string $depot,
    ) {}
}

/**
 * A sticker the printer would not take.
 */
final class StickerRefused extends RuntimeException
{
    public static function for(string $code, string $depot): self
    {
        return new self(sprintf(
            'The sticker %s for %s was refused.',
            $code,
            $depot,
        ));
    }
}

/**
 * The desk that prints the stickers of a depot's parcels.
 */
#[Righteous(UntypedClassConstant::class)]
final class ParcelStickerDesk
{
    private const string DEPOT = 'north';

    #[Sinful(InlineArgument::class)]
    public function stickerFor(string $parcel, string $route): ParcelSticker
    {
        return new ParcelSticker(
            strtoupper("{$route}-{$parcel}"),
            self::DEPOT,
        );
    }

    #[Fixed(InlineArgument::class)]
    public function namedSticker(string $parcel, string $route): ParcelSticker
    {
        return new ParcelSticker($this->codeOf($parcel, $route), self::DEPOT);
    }

    #[Righteous(InlineArgument::class)]
    public function depotSticker(string $parcel): ParcelSticker
    {
        $code = strtoupper($parcel);

        return new ParcelSticker(
            $code,
            strtolower(self::DEPOT),
        );
    }

    private function codeOf(string $parcel, string $route): string
    {
        return strtoupper("{$route}-{$parcel}");
    }
}
