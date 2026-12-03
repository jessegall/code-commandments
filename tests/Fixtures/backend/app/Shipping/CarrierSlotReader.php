<?php

namespace Shop\Shipping;

use JesseGall\CodeCommandments\Sins\Backend\StringMatchMirrorsEnum;
use JesseGall\CodeCommandments\Testing\Righteous;

/**
 * Reads a carrier template's slot by the keys it holds; the keys happen to share the ShippingMethod values.
 */
final class CarrierSlotReader
{
    #[Righteous(StringMatchMirrorsEnum::class)]
    public function service(array $slot): string
    {
        if (array_keys($slot) === ['standard', 'express']) {
            return $slot['express'];
        }

        return match (true) {
            array_keys($slot) === ['standard', 'pickup'] => $slot['pickup'],
            strlen(implode('', $slot)) > 40 => 'long',
            default => 'none',
        };
    }
}
