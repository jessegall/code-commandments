<?php

namespace Shop\Http\Pages;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use Spatie\LaravelData\Attributes\FromContainer;
use Spatie\LaravelData\Attributes\Hidden;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Dto;
use Spatie\TypeScriptTransformer\Attributes\TypeScript;

/**
 * The page a shopper prints a return label from.
 */
#[TypeScript]
final class ReturnLabelPage extends Data
{
    public function __construct(
        public readonly ReturnAddress $address,
        #[Hidden]
        #[FromContainer(LabelPrinterSettings::class)]
        public readonly LabelPrinterSettings $printer,
    ) {}
}

/**
 * Where a returned parcel goes; the page shows it, so it leaves the server.
 */
#[Sinful(LeavingDto::class)]
final class ReturnAddress extends Dto
{
    private const string HOME_COUNTRY = 'NL';

    public function __construct(
        public readonly string $warehouse,
        public readonly string $street,
        public readonly string $postcode,
        public readonly string $country,
    ) {}

    #[Sinful(TernaryWork::class)]
    public function label(): string
    {
        $postcode = strtoupper(str_replace(' ', '', $this->postcode));

        return $this->country === self::HOME_COUNTRY
            ? sprintf("%s\n%s\n%s", $this->warehouse, $this->street, $postcode)
            : sprintf("%s\n%s\n%s %s", $this->warehouse, $this->street, $postcode, $this->country);
    }
}

/**
 * The printer the page is drawn for, injected and hidden, so it never reaches the page.
 */
#[Righteous(LeavingDto::class)]
final class LabelPrinterSettings extends Dto
{
    public function __construct(public readonly int $dotsPerInch) {}
}
