# HistoricalJobResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**HistoricalJobResponseAttributes**](HistoricalJobResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the job. | [optional] 
**Type** | Pointer to [**HistoricalJobDataType**](HistoricalJobDataType.md) |  | [optional] 

## Methods

### NewHistoricalJobResponseData

`func NewHistoricalJobResponseData() *HistoricalJobResponseData`

NewHistoricalJobResponseData instantiates a new HistoricalJobResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHistoricalJobResponseDataWithDefaults

`func NewHistoricalJobResponseDataWithDefaults() *HistoricalJobResponseData`

NewHistoricalJobResponseDataWithDefaults instantiates a new HistoricalJobResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *HistoricalJobResponseData) GetAttributes() HistoricalJobResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *HistoricalJobResponseData) GetAttributesOk() (*HistoricalJobResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *HistoricalJobResponseData) SetAttributes(v HistoricalJobResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *HistoricalJobResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *HistoricalJobResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *HistoricalJobResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *HistoricalJobResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *HistoricalJobResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *HistoricalJobResponseData) GetType() HistoricalJobDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HistoricalJobResponseData) GetTypeOk() (*HistoricalJobDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HistoricalJobResponseData) SetType(v HistoricalJobDataType)`

SetType sets Type field to given value.

### HasType

`func (o *HistoricalJobResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


