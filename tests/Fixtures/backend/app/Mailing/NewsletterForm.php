<?php

namespace Shop\Mailing;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The newsletter sign-up form's checks, with the topic a reader picked.
 */
final class NewsletterForm
{
    use ReadsUnsubscribe;

    /**
     * @return array<string, list<string>>
     */
    #[Righteous(SingleKeySpread::class)]
    public function rules(): array
    {
        return [
            'email' => ['required', 'email'],
            ...$this->unsubscribeRules(),
        ];
    }

    /**
     * @return array<string, list<string>>
     */
    #[Sinful(SingleKeySpread::class)]
    public function topicRules(): array
    {
        return [
            ...self::topic(),
            'email' => ['required', 'email'],
        ];
    }

    /**
     * @return array{topic: list<string>}
     */
    private static function topic(): array
    {
        return ['topic' => ['required', 'in:recipes,offers']];
    }
}
