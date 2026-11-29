package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
)

func TestANameAnotherFlagHasIsTakenWhateverItsCase(t *testing.T) {
	names := catalog.NamesOf([]catalog.Flag{catalog.OpenFlag("r-0000000001", "Bavaria", openedAt)})

	require.ErrorIs(t, names.Free("germany", ""), catalog.ErrNameTaken, "a flag the game ships with")
	require.ErrorIs(t, names.Free("FRANCE", "r-0000000001"), catalog.ErrNameTaken)
	require.ErrorIs(t, names.Free("BAVARIA", ""), catalog.ErrNameTaken, "a flag opened since")
	require.ErrorIs(t, names.Free("bavaria", "r-0000000002"), catalog.ErrNameTaken)
	require.NoError(t, names.Free("BAVARIA", "r-0000000001"), "its own name, in another case")
	require.NoError(t, names.Free("Savoy", ""))
}

func TestANameAnApprovedSubmissionHoldsIsTakenUnlessAFlagHasIt(t *testing.T) {
	names := catalog.NamesOf([]catalog.Flag{catalog.OpenFlag("r-0000000001", "Holy Roman Empire", openedAt)},
		"Kurdistan", "holy roman empire")

	require.ErrorIs(t, names.Free("KURDISTAN", ""), catalog.ErrNameTaken, "held for an approval, whatever its case")
	require.ErrorIs(t, names.Free("kurdistan", "r-0000000001"), catalog.ErrNameTaken, "by a rename too")
	require.NoError(t, names.Free("Holy Roman Empire", "r-0000000001"), "a flag that has the name keeps it")
	require.ErrorIs(t, names.Free("Holy Roman Empire", ""), catalog.ErrNameTaken)
	require.NoError(t, catalog.NamesOf(nil).Free("Kurdistan", ""), "an opening reads the flags' names alone")
}
