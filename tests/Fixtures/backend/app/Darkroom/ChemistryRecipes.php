<?php

namespace Shop\Darkroom;

use JesseGall\CodeCommandments\Testing\Righteous;

/**
 * One step of a darkroom recipe: a chemical, how long it acts and at what heat.
 */
final readonly class RecipeStep
{
    private function __construct(public string $chemical, public int $seconds, public int $celsius) {}

    public static function of(string $chemical, int $seconds, int $celsius): self
    {
        return new self($chemical, $seconds, $celsius);
    }
}

/**
 * The steps of a darkroom recipe, in the order they are poured.
 */
final readonly class Recipe
{
    /**
     * @param  list<RecipeStep>  $steps
     */
    private function __construct(public string $film, public array $steps) {}

    public static function for(string $film): self
    {
        return new self($film, []);
    }

    public function then(string $chemical, int $seconds, int $celsius): self
    {
        return new self($this->film, [...$this->steps, RecipeStep::of($chemical, $seconds, $celsius)]);
    }

    public function rinsed(int $seconds): self
    {
        return $this->then('water', $seconds, 20);
    }

    public function agitated(int $everySeconds): self
    {
        return $this->then('agitation', $everySeconds, 0);
    }

    public function dried(int $minutes): self
    {
        return $this->then('drying-cabinet', $minutes * 60, 40);
    }

    public function stabilised(int $seconds): self
    {
        return $this->then('stabiliser', $seconds, 20);
    }
}

/**
 * The darkroom's recipes, one per film: each a list of fixed steps.
 */
#[Righteous(DivergentTwin::class)]
final class ChemistryRecipes
{
    public function blackAndWhite(): Recipe
    {
        return Recipe::for('ilford-hp5')
            ->then('developer', 540, 20)
            ->agitated(60)
            ->then('stop-bath', 30, 20)
            ->then('fixer', 300, 20)
            ->rinsed(600)
            ->dried(30);
    }

    public function colourNegative(): Recipe
    {
        return Recipe::for('kodak-portra')
            ->then('developer', 195, 38)
            ->agitated(30)
            ->then('bleach', 390, 38)
            ->then('fixer', 390, 38)
            ->rinsed(180)
            ->stabilised(60)
            ->dried(20);
    }

    public function slide(): Recipe
    {
        return Recipe::for('fuji-velvia')
            ->then('first-developer', 360, 38)
            ->then('colour-developer', 360, 38)
            ->then('bleach-fix', 360, 38)
            ->rinsed(240);
    }
}
