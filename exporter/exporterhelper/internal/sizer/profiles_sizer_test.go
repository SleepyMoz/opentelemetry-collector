// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package sizer // import "go.opentelemetry.io/collector/exporter/exporterhelper/internal/sizer"

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.opentelemetry.io/collector/pdata/pprofile"
	"go.opentelemetry.io/collector/pdata/testdata"
)

func TestProfilesCountSizer(t *testing.T) {
	pd := testdata.GenerateProfiles(5)
	sizer := ProfilesCountSizer{}
	require.Equal(t, 5, sizer.ProfilesSize(pd))

	rp := pd.ResourceProfiles().At(0)
	require.Equal(t, 5, sizer.ResourceProfilesSize(rp))

	sp := rp.ScopeProfiles().At(0)
	require.Equal(t, 5, sizer.ScopeProfilesSize(sp))

	for k := 0; k < sp.Profiles().Len(); k++ {
		require.Equal(t, 1, sizer.ProfileSize(sp.Profiles().At(k)))
	}

	prevSize := sizer.ScopeProfilesSize(sp)
	profile := sp.Profiles().At(0)
	profile.Samples().AppendEmpty()
	profile.Samples().AppendEmpty()
	require.Equal(t, prevSize+2, sizer.ScopeProfilesSize(sp))
	require.Equal(t, 3, sizer.ProfileSize(profile))
	require.Equal(t, 7, sizer.ProfilesSize(pd))
	require.Equal(t, 7, sizer.ResourceProfilesSize(rp))
}

func TestProfilesCountSizerWithMultiSampleProfileSharesUnit(t *testing.T) {
	pd := pprofile.NewProfiles()
	sp := pd.ResourceProfiles().AppendEmpty().ScopeProfiles().AppendEmpty()
	for i := 0; i < 2; i++ {
		profile := sp.Profiles().AppendEmpty()
		for j := 0; j < 3; j++ {
			profile.Samples().AppendEmpty()
		}
	}

	sizer := ProfilesCountSizer{}
	require.Equal(t, 6, sizer.ProfilesSize(pd))
	require.Equal(t, 6, sizer.ResourceProfilesSize(pd.ResourceProfiles().At(0)))
	require.Equal(t, 6, sizer.ScopeProfilesSize(sp))
	require.Equal(t, 3, sizer.ProfileSize(sp.Profiles().At(0)))
	require.Equal(t, 3, sizer.ProfileSize(sp.Profiles().At(1)))
}
