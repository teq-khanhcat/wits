import { useState } from 'react';

export function useGameDrafts() {
  const [description, setDescription] = useState('');
  const [selectedVote, setSelectedVote] = useState('');
  const [selectedSuspect, setSelectedSuspect] = useState('');
  const [statement, setStatement] = useState('');
  const [wordHeld, setWordHeld] = useState(false);
  const [rememberedWordKey, setRememberedWordKey] = useState('');
  const [continuedTieKey, setContinuedTieKey] = useState('');

  return {
    description,
    setDescription,
    selectedVote,
    setSelectedVote,
    selectedSuspect,
    setSelectedSuspect,
    statement,
    setStatement,
    wordHeld,
    setWordHeld,
    rememberedWordKey,
    setRememberedWordKey,
    continuedTieKey,
    setContinuedTieKey,
  };
}

export type GameDrafts = ReturnType<typeof useGameDrafts>;
