<?php

namespace Illuminate\Support\Facades;

/**
 * @method static \Illuminate\Http\Client\PendingRequest timeout(int|float $seconds)
 * @method static \Illuminate\Http\Client\PendingRequest withToken(string $token)
 * @method static \Illuminate\Http\Client\Response get(string $url, array $query = [])
 * @method static \Illuminate\Http\Client\Response post(string $url, array $data = [])
 */
class Http extends \Illuminate\Support\Facades\Facade
{
    /** @return string */
    protected static function getFacadeAccessor() {}
    /** @return \Illuminate\Http\Client\Factory */
    public static function fake($callback = NULL) {}
    /** @return \Illuminate\Http\Client\ResponseSequence */
    public static function fakeSequence(string $urlPattern = '*') {}
    /** @return \Illuminate\Http\Client\Factory */
    public static function preventStrayRequests($prevent = true) {}
    /** @return \Illuminate\Http\Client\Factory */
    public static function stubUrl($url, $callback) {}
}
