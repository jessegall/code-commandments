<?php

namespace Shop\Mailing;

/**
 * A mailing form's unsubscribe field: read from the request and checked under its one name.
 */
trait ReadsUnsubscribe
{
    /**
     * @return array{unsubscribe: list<string>}
     */
    protected function unsubscribeRules(): array
    {
        return ['unsubscribe' => ['boolean']];
    }
}
