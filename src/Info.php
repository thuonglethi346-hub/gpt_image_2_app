<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.gpt-image-2.app';

    public static function getInfo(): array
    {
        return [
            'name' => 'gpt_image_2_app',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'GPT Image 2 official website backlink helper package.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
