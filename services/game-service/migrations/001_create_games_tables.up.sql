-- Create game status enum
CREATE TYPE game_status AS ENUM ('waiting', 'in_progress', 'finished', 'aborted');

-- Create tile type enum
CREATE TYPE tile_type AS ENUM ('number', 'operator', 'equals');

-- Create games table
CREATE TABLE IF NOT EXISTS games (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status game_status DEFAULT 'waiting',
    current_player_id UUID,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create game_players table
CREATE TABLE IF NOT EXISTS game_players (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    player_id UUID NOT NULL,
    username VARCHAR(50) NOT NULL,
    score INTEGER DEFAULT 0,
    is_turn BOOLEAN DEFAULT FALSE,
    hand JSONB DEFAULT '[]',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create board_positions table
CREATE TABLE IF NOT EXISTS board_positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    row_pos INTEGER NOT NULL,
    col_pos INTEGER NOT NULL,
    tile_id VARCHAR(50),
    tile_type tile_type,
    tile_value VARCHAR(10),
    tile_points INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(game_id, row_pos, col_pos)
);

-- Create moves table
CREATE TABLE IF NOT EXISTS moves (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    player_id UUID NOT NULL,
    equation VARCHAR(255) NOT NULL,
    points_scored INTEGER DEFAULT 0,
    positions JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create tile_bag table
CREATE TABLE IF NOT EXISTS tile_bags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    tiles JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes
CREATE INDEX idx_games_status ON games(status);
CREATE INDEX idx_games_current_player ON games(current_player_id);
CREATE INDEX idx_game_players_game_id ON game_players(game_id);
CREATE INDEX idx_game_players_player_id ON game_players(player_id);
CREATE INDEX idx_board_positions_game_id ON board_positions(game_id);
CREATE INDEX idx_moves_game_id ON moves(game_id);
CREATE INDEX idx_moves_player_id ON moves(player_id);
CREATE INDEX idx_tile_bags_game_id ON tile_bags(game_id);

-- Create trigger to update updated_at column for games
CREATE TRIGGER update_games_updated_at
    BEFORE UPDATE ON games
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();