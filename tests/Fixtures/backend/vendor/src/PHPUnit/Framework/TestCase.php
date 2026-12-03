<?php

namespace PHPUnit\Framework;

abstract class TestCase extends Assert
{
    public function expectException(string $exception): void {}
    public function expectExceptionMessage(string $message): void {}
}
