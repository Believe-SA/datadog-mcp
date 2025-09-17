# HourlyUsageAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountName** | Pointer to **string** | The account name. | [optional] 
**AccountPublicId** | Pointer to **string** | The account public ID. | [optional] 
**Measurements** | Pointer to [**[]HourlyUsageMeasurement**](HourlyUsageMeasurement.md) | List of the measured usage values for the product family for the org for the time period. | [optional] 
**OrgName** | Pointer to **string** | The organization name. | [optional] 
**ProductFamily** | Pointer to **string** | The product for which usage is being reported. | [optional] 
**PublicId** | Pointer to **string** | The organization public ID. | [optional] 
**Region** | Pointer to **string** | The region of the Datadog instance that the organization belongs to. | [optional] 
**Timestamp** | Pointer to **time.Time** | Datetime in ISO-8601 format, UTC. The hour for the usage. | [optional] 

## Methods

### NewHourlyUsageAttributes

`func NewHourlyUsageAttributes() *HourlyUsageAttributes`

NewHourlyUsageAttributes instantiates a new HourlyUsageAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHourlyUsageAttributesWithDefaults

`func NewHourlyUsageAttributesWithDefaults() *HourlyUsageAttributes`

NewHourlyUsageAttributesWithDefaults instantiates a new HourlyUsageAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountName

`func (o *HourlyUsageAttributes) GetAccountName() string`

GetAccountName returns the AccountName field if non-nil, zero value otherwise.

### GetAccountNameOk

`func (o *HourlyUsageAttributes) GetAccountNameOk() (*string, bool)`

GetAccountNameOk returns a tuple with the AccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountName

`func (o *HourlyUsageAttributes) SetAccountName(v string)`

SetAccountName sets AccountName field to given value.

### HasAccountName

`func (o *HourlyUsageAttributes) HasAccountName() bool`

HasAccountName returns a boolean if a field has been set.

### GetAccountPublicId

`func (o *HourlyUsageAttributes) GetAccountPublicId() string`

GetAccountPublicId returns the AccountPublicId field if non-nil, zero value otherwise.

### GetAccountPublicIdOk

`func (o *HourlyUsageAttributes) GetAccountPublicIdOk() (*string, bool)`

GetAccountPublicIdOk returns a tuple with the AccountPublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountPublicId

`func (o *HourlyUsageAttributes) SetAccountPublicId(v string)`

SetAccountPublicId sets AccountPublicId field to given value.

### HasAccountPublicId

`func (o *HourlyUsageAttributes) HasAccountPublicId() bool`

HasAccountPublicId returns a boolean if a field has been set.

### GetMeasurements

`func (o *HourlyUsageAttributes) GetMeasurements() []HourlyUsageMeasurement`

GetMeasurements returns the Measurements field if non-nil, zero value otherwise.

### GetMeasurementsOk

`func (o *HourlyUsageAttributes) GetMeasurementsOk() (*[]HourlyUsageMeasurement, bool)`

GetMeasurementsOk returns a tuple with the Measurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasurements

`func (o *HourlyUsageAttributes) SetMeasurements(v []HourlyUsageMeasurement)`

SetMeasurements sets Measurements field to given value.

### HasMeasurements

`func (o *HourlyUsageAttributes) HasMeasurements() bool`

HasMeasurements returns a boolean if a field has been set.

### GetOrgName

`func (o *HourlyUsageAttributes) GetOrgName() string`

GetOrgName returns the OrgName field if non-nil, zero value otherwise.

### GetOrgNameOk

`func (o *HourlyUsageAttributes) GetOrgNameOk() (*string, bool)`

GetOrgNameOk returns a tuple with the OrgName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgName

`func (o *HourlyUsageAttributes) SetOrgName(v string)`

SetOrgName sets OrgName field to given value.

### HasOrgName

`func (o *HourlyUsageAttributes) HasOrgName() bool`

HasOrgName returns a boolean if a field has been set.

### GetProductFamily

`func (o *HourlyUsageAttributes) GetProductFamily() string`

GetProductFamily returns the ProductFamily field if non-nil, zero value otherwise.

### GetProductFamilyOk

`func (o *HourlyUsageAttributes) GetProductFamilyOk() (*string, bool)`

GetProductFamilyOk returns a tuple with the ProductFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductFamily

`func (o *HourlyUsageAttributes) SetProductFamily(v string)`

SetProductFamily sets ProductFamily field to given value.

### HasProductFamily

`func (o *HourlyUsageAttributes) HasProductFamily() bool`

HasProductFamily returns a boolean if a field has been set.

### GetPublicId

`func (o *HourlyUsageAttributes) GetPublicId() string`

GetPublicId returns the PublicId field if non-nil, zero value otherwise.

### GetPublicIdOk

`func (o *HourlyUsageAttributes) GetPublicIdOk() (*string, bool)`

GetPublicIdOk returns a tuple with the PublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicId

`func (o *HourlyUsageAttributes) SetPublicId(v string)`

SetPublicId sets PublicId field to given value.

### HasPublicId

`func (o *HourlyUsageAttributes) HasPublicId() bool`

HasPublicId returns a boolean if a field has been set.

### GetRegion

`func (o *HourlyUsageAttributes) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *HourlyUsageAttributes) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *HourlyUsageAttributes) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *HourlyUsageAttributes) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetTimestamp

`func (o *HourlyUsageAttributes) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *HourlyUsageAttributes) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *HourlyUsageAttributes) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *HourlyUsageAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


