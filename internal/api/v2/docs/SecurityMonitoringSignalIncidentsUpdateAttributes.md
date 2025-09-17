# SecurityMonitoringSignalIncidentsUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IncidentIds** | **[]int64** | Array of incidents that are associated with this signal. | 
**Version** | Pointer to **int64** | Version of the updated signal. If server side version is higher, update will be rejected. | [optional] 

## Methods

### NewSecurityMonitoringSignalIncidentsUpdateAttributes

`func NewSecurityMonitoringSignalIncidentsUpdateAttributes(incidentIds []int64, ) *SecurityMonitoringSignalIncidentsUpdateAttributes`

NewSecurityMonitoringSignalIncidentsUpdateAttributes instantiates a new SecurityMonitoringSignalIncidentsUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalIncidentsUpdateAttributesWithDefaults

`func NewSecurityMonitoringSignalIncidentsUpdateAttributesWithDefaults() *SecurityMonitoringSignalIncidentsUpdateAttributes`

NewSecurityMonitoringSignalIncidentsUpdateAttributesWithDefaults instantiates a new SecurityMonitoringSignalIncidentsUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIncidentIds

`func (o *SecurityMonitoringSignalIncidentsUpdateAttributes) GetIncidentIds() []int64`

GetIncidentIds returns the IncidentIds field if non-nil, zero value otherwise.

### GetIncidentIdsOk

`func (o *SecurityMonitoringSignalIncidentsUpdateAttributes) GetIncidentIdsOk() (*[]int64, bool)`

GetIncidentIdsOk returns a tuple with the IncidentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidentIds

`func (o *SecurityMonitoringSignalIncidentsUpdateAttributes) SetIncidentIds(v []int64)`

SetIncidentIds sets IncidentIds field to given value.


### GetVersion

`func (o *SecurityMonitoringSignalIncidentsUpdateAttributes) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SecurityMonitoringSignalIncidentsUpdateAttributes) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SecurityMonitoringSignalIncidentsUpdateAttributes) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SecurityMonitoringSignalIncidentsUpdateAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


