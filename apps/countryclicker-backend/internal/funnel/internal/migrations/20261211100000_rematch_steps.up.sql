-- rematch: a press on Rematch, kept with the match that ended. rematch_started: a rematch's match starts.
ALTER TYPE step ADD VALUE IF NOT EXISTS 'rematch';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'rematch_started';
