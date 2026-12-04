<?php

namespace Shop\Rentals;

use Illuminate\Database\Eloquent\Model;
use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A rental agreement asked to change after it ended.
 */
final class AgreementEnded extends \LogicException
{
    public static function alreadyOn(string $endedOn): self
    {
        return new self(sprintf('The agreement already ended on %s.', $endedOn));
    }

    public static function cannotRenew(): self
    {
        return new self('An ended agreement cannot be renewed.');
    }
}

/**
 * No agreement was signed for a rented item.
 */
final class AgreementMissing extends \RuntimeException
{
    public static function forItem(int $item): self
    {
        return new self("No agreement was signed for item {$item}.");
    }
}

/**
 * The agreement a shopper signs for a rental, ended when the item comes back.
 */
final class RentalAgreement extends Model
{
    #[Sinful(ModelThrowsOutsideAssert::class)]
    public function end(string $returnedOn): void
    {
        if ($this->getAttribute('ended_on') !== null) {
            throw AgreementEnded::alreadyOn($this->getAttribute('ended_on'));
        }
        $this->setAttribute('ended_on', $returnedOn);
    }

    #[Fixed(ModelThrowsOutsideAssert::class)]
    public function renew(string $until): void
    {
        $this->assertStillRunning();
        $this->setAttribute('runs_until', $until);
    }

    #[Righteous(ModelThrowsOutsideAssert::class)]
    public static function findForItem(int $item): self
    {
        return self::query()->where('item_id', $item)->firstOr(fn () => throw AgreementMissing::forItem($item));
    }

    #[Righteous(ModelThrowsOutsideAssert::class)]
    private function assertStillRunning(): void
    {
        if ($this->getAttribute('ended_on') !== null) {
            throw AgreementEnded::cannotRenew();
        }
    }
}
