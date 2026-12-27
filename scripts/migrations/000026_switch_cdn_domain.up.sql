UPDATE games
SET logo_url = replace(logo_url, 'https://i.game-library.space/', 'https://i.game-library.app/'),
    screenshots = replace(screenshots::text, 'https://i.game-library.space/', 'https://i.game-library.app/')::text[]
WHERE logo_url LIKE 'https://i.game-library.space/%'
   OR screenshots::text LIKE '%https://i.game-library.space/%';
