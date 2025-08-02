-- Drop trigger
DROP TRIGGER IF EXISTS update_games_updated_at ON games;

-- Drop indexes
DROP INDEX IF EXISTS idx_tile_bags_game_id;
DROP INDEX IF EXISTS idx_moves_player_id;
DROP INDEX IF EXISTS idx_moves_game_id;
DROP INDEX IF EXISTS idx_board_positions_game_id;
DROP INDEX IF EXISTS idx_game_players_player_id;
DROP INDEX IF EXISTS idx_game_players_game_id;
DROP INDEX IF EXISTS idx_games_current_player;
DROP INDEX IF EXISTS idx_games_status;

-- Drop tables
DROP TABLE IF EXISTS tile_bags;
DROP TABLE IF EXISTS moves;
DROP TABLE IF EXISTS board_positions;
DROP TABLE IF EXISTS game_players;
DROP TABLE IF EXISTS games;

-- Drop enums
DROP TYPE IF EXISTS tile_type;
DROP TYPE IF EXISTS game_status;