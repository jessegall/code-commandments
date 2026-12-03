<?php

namespace Shop\Kitchen;

/**
 * The dishes a kitchen cooked for one service.
 */
final readonly class Menu
{
    /**
     * @param  list<string>  $dishes
     */
    public function __construct(public array $dishes) {}
}
