<?php

namespace PHPUnit\Framework;

abstract class Assert
{
    public static function assertSame(mixed $expected, mixed $actual, string $message = ''): void {}
    public static function assertEquals(mixed $expected, mixed $actual, string $message = ''): void {}
    public static function assertStringContainsString(string $needle, string $haystack, string $message = ''): void {}
    public static function assertTrue(mixed $condition, string $message = ''): void {}
    public static function assertCount(int $expectedCount, iterable $haystack, string $message = ''): void {}
    public static function assertEmpty(mixed $actual, string $message = ''): void {}
    public static function assertNull(mixed $actual, string $message = ''): void {}
}
