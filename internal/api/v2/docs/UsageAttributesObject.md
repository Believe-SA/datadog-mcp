# UsageAttributesObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OrgName** | Pointer to **string** | The organization name. | [optional] 
**ProductFamily** | Pointer to **string** | The product for which usage is being reported. | [optional] 
**PublicId** | Pointer to **string** | The organization public ID. | [optional] 
**Region** | Pointer to **string** | The region of the Datadog instance that the organization belongs to. | [optional] 
**Timeseries** | Pointer to [**[]UsageTimeSeriesObject**](UsageTimeSeriesObject.md) | List of usage data reported for each requested hour. | [optional] 
**UsageType** | Pointer to [**HourlyUsageType**](HourlyUsageType.md) |  | [optional] 

## Methods

### NewUsageAttributesObject

`func NewUsageAttributesObject() *UsageAttributesObject`

NewUsageAttributesObject instantiates a new UsageAttributesObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageAttributesObjectWithDefaults

`func NewUsageAttributesObjectWithDefaults() *UsageAttributesObject`

NewUsageAttributesObjectWithDefaults instantiates a new UsageAttributesObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrgName

`func (o *UsageAttributesObject) GetOrgName() string`

GetOrgName returns the OrgName field if non-nil, zero value otherwise.

### GetOrgNameOk

`func (o *UsageAttributesObject) GetOrgNameOk() (*string, bool)`

GetOrgNameOk returns a tuple with the OrgName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgName

`func (o *UsageAttributesObject) SetOrgName(v string)`

SetOrgName sets OrgName field to given value.

### HasOrgName

`func (o *UsageAttributesObject) HasOrgName() bool`

HasOrgName returns a boolean if a field has been set.

### GetProductFamily

`func (o *UsageAttributesObject) GetProductFamily() string`

GetProductFamily returns the ProductFamily field if non-nil, zero value otherwise.

### GetProductFamilyOk

`func (o *UsageAttributesObject) GetProductFamilyOk() (*string, bool)`

GetProductFamilyOk returns a tuple with the ProductFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductFamily

`func (o *UsageAttributesObject) SetProductFamily(v string)`

SetProductFamily sets ProductFamily field to given value.

### HasProductFamily

`func (o *UsageAttributesObject) HasProductFamily() bool`

HasProductFamily returns a boolean if a field has been set.

### GetPublicId

`func (o *UsageAttributesObject) GetPublicId() string`

GetPublicId returns the PublicId field if non-nil, zero value otherwise.

### GetPublicIdOk

`func (o *UsageAttributesObject) GetPublicIdOk() (*string, bool)`

GetPublicIdOk returns a tuple with the PublicId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicId

`func (o *UsageAttributesObject) SetPublicId(v string)`

SetPublicId sets PublicId field to given value.

### HasPublicId

`func (o *UsageAttributesObject) HasPublicId() bool`

HasPublicId returns a boolean if a field has been set.

### GetRegion

`func (o *UsageAttributesObject) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *UsageAttributesObject) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *UsageAttributesObject) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *UsageAttributesObject) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetTimeseries

`func (o *UsageAttributesObject) GetTimeseries() []UsageTimeSeriesObject`

GetTimeseries returns the Timeseries field if non-nil, zero value otherwise.

### GetTimeseriesOk

`func (o *UsageAttributesObject) GetTimeseriesOk() (*[]UsageTimeSeriesObject, bool)`

GetTimeseriesOk returns a tuple with the Timeseries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeseries

`func (o *UsageAttributesObject) SetTimeseries(v []UsageTimeSeriesObject)`

SetTimeseries sets Timeseries field to given value.

### HasTimeseries

`func (o *UsageAttributesObject) HasTimeseries() bool`

HasTimeseries returns a boolean if a field has been set.

### GetUsageType

`func (o *UsageAttributesObject) GetUsageType() HourlyUsageType`

GetUsageType returns the UsageType field if non-nil, zero value otherwise.

### GetUsageTypeOk

`func (o *UsageAttributesObject) GetUsageTypeOk() (*HourlyUsageType, bool)`

GetUsageTypeOk returns a tuple with the UsageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageType

`func (o *UsageAttributesObject) SetUsageType(v HourlyUsageType)`

SetUsageType sets UsageType field to given value.

### HasUsageType

`func (o *UsageAttributesObject) HasUsageType() bool`

HasUsageType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


