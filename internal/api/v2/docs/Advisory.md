# Advisory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BaseSeverity** | **string** | Advisory base severity. | 
**Id** | **string** | Advisory id. | 
**Severity** | Pointer to **string** | Advisory Datadog severity. | [optional] 

## Methods

### NewAdvisory

`func NewAdvisory(baseSeverity string, id string, ) *Advisory`

NewAdvisory instantiates a new Advisory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdvisoryWithDefaults

`func NewAdvisoryWithDefaults() *Advisory`

NewAdvisoryWithDefaults instantiates a new Advisory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBaseSeverity

`func (o *Advisory) GetBaseSeverity() string`

GetBaseSeverity returns the BaseSeverity field if non-nil, zero value otherwise.

### GetBaseSeverityOk

`func (o *Advisory) GetBaseSeverityOk() (*string, bool)`

GetBaseSeverityOk returns a tuple with the BaseSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseSeverity

`func (o *Advisory) SetBaseSeverity(v string)`

SetBaseSeverity sets BaseSeverity field to given value.


### GetId

`func (o *Advisory) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Advisory) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Advisory) SetId(v string)`

SetId sets Id field to given value.


### GetSeverity

`func (o *Advisory) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *Advisory) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *Advisory) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *Advisory) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


