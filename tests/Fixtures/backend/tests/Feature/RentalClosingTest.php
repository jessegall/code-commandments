<?php

namespace Shop\Tests\Feature;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Sinful;
use PHPUnit\Framework\TestCase;
use Shop\Rentals\RentalClosed;

final class RentalClosingTest extends TestCase
{
    #[Sinful(SentenceAssertion::class)]
    public function test_an_ended_rental_refuses_to_extend(): void
    {
        $this->expectExceptionMessage('Rental 7 has ended.');

        throw RentalClosed::forRental(7);
    }

    #[Fixed(SentenceAssertion::class)]
    public function test_an_ended_rental_is_refused_by_its_failure(): void
    {
        $this->expectException(RentalClosed::class);

        throw RentalClosed::forRental(7);
    }
}
