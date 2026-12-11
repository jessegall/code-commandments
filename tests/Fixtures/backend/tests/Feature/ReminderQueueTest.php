<?php

namespace Shop\Tests\Feature;

use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;
use PHPUnit\Framework\TestCase;

final class ReminderQueueTest extends TestCase
{
    private array $sent = [];

    #[Sinful(AbsenceAfterFixedWait::class)]
    public function test_an_expired_reminder_is_not_sent(): void
    {
        $this->sendDue(['expired']);
        usleep(20000);

        $this->assertCount(0, $this->sent);
    }

    #[Fixed(AbsenceAfterFixedWait::class)]
    public function test_only_the_due_reminder_is_sent(): void
    {
        $this->sendDue(['expired', 'due']);

        $this->assertSame(['due'], $this->sent);
    }

    #[Righteous(AbsenceAfterFixedWait::class)]
    public function test_the_due_reminder_goes_out_after_the_pause(): void
    {
        $this->sendDue(['expired', 'due']);
        usleep(20000);

        $this->assertSame(['due'], $this->sent);
        $this->assertCount(1, $this->sent);
    }

    #[Righteous(AbsenceAfterFixedWait::class)]
    public function test_an_empty_queue_sends_nothing(): void
    {
        $this->sendDue([]);

        $this->assertEmpty($this->sent);
    }

    private function sendDue(array $reminders): void
    {
        foreach ($reminders as $reminder) {
            if ($reminder === 'due') {
                $this->sent[] = $reminder;
            }
        }
    }
}
