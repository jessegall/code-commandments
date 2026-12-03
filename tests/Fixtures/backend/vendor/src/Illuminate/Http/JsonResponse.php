<?php

namespace Illuminate\Http;

class JsonResponse extends \Symfony\Component\HttpFoundation\JsonResponse
{
    use \Illuminate\Http\ResponseTrait, \Illuminate\Support\Traits\Macroable;
    public function __construct($data = NULL, $status = 200, $headers = [], $options = 0, $json = false) {}
    /** @return mixed */
    public function getData($assoc = false, $depth = 512) {}
    /** @return static */
    public function setData($data = []) {}
}
