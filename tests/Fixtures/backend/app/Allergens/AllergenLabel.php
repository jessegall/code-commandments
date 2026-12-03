<?php

namespace Shop\Allergens;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The allergens printed on a product's label, as the kitchen declared them.
 */
final class AllergenLabel
{
    /**
     * @param  list<string>  $allergens
     */
    public function __construct(private readonly array $allergens, private readonly ?string $note) {}

    #[Sinful(NegatedCondition::class)]
    public function needsWarning(): bool
    {
        if (! ($this->allergens === [] && $this->note === null)) {
            return true;
        }

        return false;
    }

    #[Righteous(NegatedCondition::class)]
    public function mentions(string $allergen): bool
    {
        return ! in_array($allergen, $this->allergens, true);
    }
}
