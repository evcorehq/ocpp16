package command

import types "github.com/evcorehq/ocpp16types"

// The spec values of each enumeration of the Command API, in the spec's
// order: the order of the ocppapi enums.

// availabilityTypes lists AvailabilityType (OCPP 1.6, section 7.4).
func availabilityTypes() []types.AvailabilityType {
	return []types.AvailabilityType{
		types.AvailabilityTypeInoperative,
		types.AvailabilityTypeOperative,
	}
}

// availabilityStatuses lists AvailabilityStatus (OCPP 1.6, section 7.3).
func availabilityStatuses() []types.AvailabilityStatus {
	return []types.AvailabilityStatus{
		types.AvailabilityStatusAccepted,
		types.AvailabilityStatusRejected,
		types.AvailabilityStatusScheduled,
	}
}

// configurationStatuses lists ConfigurationStatus (OCPP 1.6, section 7.22).
func configurationStatuses() []types.ConfigurationStatus {
	return []types.ConfigurationStatus{
		types.ConfigurationStatusAccepted,
		types.ConfigurationStatusRejected,
		types.ConfigurationStatusRebootRequired,
		types.ConfigurationStatusNotSupported,
	}
}

// clearCacheStatuses lists ClearCacheStatus (OCPP 1.6, section 7.20).
func clearCacheStatuses() []types.ClearCacheStatus {
	return []types.ClearCacheStatus{
		types.ClearCacheStatusAccepted,
		types.ClearCacheStatusRejected,
	}
}

// remoteStartStopStatuses lists RemoteStartStopStatus (OCPP 1.6, section
// 7.39).
func remoteStartStopStatuses() []types.RemoteStartStopStatus {
	return []types.RemoteStartStopStatus{
		types.RemoteStartStopStatusAccepted,
		types.RemoteStartStopStatusRejected,
	}
}

// resetTypes lists ResetType (OCPP 1.6, section 7.42).
func resetTypes() []types.ResetType {
	return []types.ResetType{types.ResetTypeHard, types.ResetTypeSoft}
}

// resetStatuses lists ResetStatus (OCPP 1.6, section 7.41).
func resetStatuses() []types.ResetStatus {
	return []types.ResetStatus{
		types.ResetStatusAccepted,
		types.ResetStatusRejected,
	}
}

// unlockStatuses lists UnlockStatus (OCPP 1.6, section 7.46).
func unlockStatuses() []types.UnlockStatus {
	return []types.UnlockStatus{
		types.UnlockStatusUnlocked,
		types.UnlockStatusUnlockFailed,
		types.UnlockStatusNotSupported,
	}
}
