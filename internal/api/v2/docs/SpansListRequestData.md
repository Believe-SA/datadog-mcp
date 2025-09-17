# SpansListRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SpansListRequestAttributes**](SpansListRequestAttributes.md) |  | [optional] 
**Type** | Pointer to [**SpansListRequestType**](SpansListRequestType.md) |  | [optional] [default to SEARCH_REQUEST]

## Methods

### NewSpansListRequestData

`func NewSpansListRequestData() *SpansListRequestData`

NewSpansListRequestData instantiates a new SpansListRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansListRequestDataWithDefaults

`func NewSpansListRequestDataWithDefaults() *SpansListRequestData`

NewSpansListRequestDataWithDefaults instantiates a new SpansListRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SpansListRequestData) GetAttributes() SpansListRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SpansListRequestData) GetAttributesOk() (*SpansListRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SpansListRequestData) SetAttributes(v SpansListRequestAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SpansListRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *SpansListRequestData) GetType() SpansListRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SpansListRequestData) GetTypeOk() (*SpansListRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SpansListRequestData) SetType(v SpansListRequestType)`

SetType sets Type field to given value.

### HasType

`func (o *SpansListRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


