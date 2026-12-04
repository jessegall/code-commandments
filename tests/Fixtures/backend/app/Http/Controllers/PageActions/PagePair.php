<?php

namespace Shop\Http\Controllers\PageActions;

use JesseGall\CodeCommandments\Sins\Backend\Laravel\DuplicateRouteAction;
use JesseGall\CodeCommandments\Testing\Righteous;
use Spatie\LaravelData\Data;

/**
 * The opening hours page: the hours of each weekday, filled from what the page is built from.
 */
final class OpeningHoursPage extends Data
{
    /**
     * @param  array<string, string>  $hours
     */
    public function __construct(public readonly array $hours = []) {}
}

/**
 * The returns policy page: how many days a shopper has to send an item back.
 */
final class ReturnsPolicyPage extends Data
{
    public function __construct(public readonly int $days = 30) {}
}

/**
 * Each page controller builds its own page through the static from() both pages inherit: two pages, two operations.
 */
final class OpeningHoursController
{
    #[Righteous(DuplicateRouteAction::class)]
    public function __invoke(): OpeningHoursPage
    {
        return OpeningHoursPage::from();
    }
}

/**
 * The returns policy page's only way in.
 */
final class ReturnsPolicyController
{
    #[Righteous(DuplicateRouteAction::class)]
    public function __invoke(): ReturnsPolicyPage
    {
        return ReturnsPolicyPage::from();
    }
}
