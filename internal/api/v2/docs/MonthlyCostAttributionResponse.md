# MonthlyCostAttributionResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]MonthlyCostAttributionBody**](MonthlyCostAttributionBody.md) | Response containing cost attribution. | [optional] 
**Meta** | Pointer to [**MonthlyCostAttributionMeta**](MonthlyCostAttributionMeta.md) |  | [optional] 

## Methods

### NewMonthlyCostAttributionResponse

`func NewMonthlyCostAttributionResponse() *MonthlyCostAttributionResponse`

NewMonthlyCostAttributionResponse instantiates a new MonthlyCostAttributionResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonthlyCostAttributionResponseWithDefaults

`func NewMonthlyCostAttributionResponseWithDefaults() *MonthlyCostAttributionResponse`

NewMonthlyCostAttributionResponseWithDefaults instantiates a new MonthlyCostAttributionResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MonthlyCostAttributionResponse) GetData() []MonthlyCostAttributionBody`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MonthlyCostAttributionResponse) GetDataOk() (*[]MonthlyCostAttributionBody, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MonthlyCostAttributionResponse) SetData(v []MonthlyCostAttributionBody)`

SetData sets Data field to given value.

### HasData

`func (o *MonthlyCostAttributionResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *MonthlyCostAttributionResponse) GetMeta() MonthlyCostAttributionMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *MonthlyCostAttributionResponse) GetMetaOk() (*MonthlyCostAttributionMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *MonthlyCostAttributionResponse) SetMeta(v MonthlyCostAttributionMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *MonthlyCostAttributionResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


