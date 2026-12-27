UPDATE games
SET logo_url = replace(logo_url, 'https://i.game-library.app/', 'https://i.game-library.space/'),
    screenshots = replace(screenshots::text, 'https://i.game-library.app/', 'https://i.game-library.space/')::text[]
WHERE logo_url LIKE 'https://i.game-library.app/%'
   OR screenshots::text LIKE '%https://i.game-library.app/%';
