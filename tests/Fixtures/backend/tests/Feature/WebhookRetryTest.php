<?php

namespace Shop\Tests\Feature;

use JesseGall\CodeCommandments\Testing\Sinful;
use PHPUnit\Framework\TestCase;

final class WebhookRetryTest extends TestCase
{
    #[Sinful(AbsenceAfterFixedWait::class)]
    public function test_a_delivered_webhook_is_not_retried(): void
    {
        $failures = [];
        $deliver = static function (int $attempt) use (&$failures): bool {
            if ($attempt > 3) {
                $failures[] = $attempt;
            }

            return true;
        };
        for ($attempt = 1; $attempt <= 3; $attempt++) {
            $deliver($attempt);
        }

        sleep(1);
        $this->assertEmpty($failures);
    }
}
