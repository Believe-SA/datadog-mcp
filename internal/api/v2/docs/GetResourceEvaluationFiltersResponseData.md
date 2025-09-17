# GetResourceEvaluationFiltersResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ResourceFilterAttributes**](ResourceFilterAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The &#x60;data&#x60; &#x60;id&#x60;. | [optional] 
**Type** | Pointer to [**ResourceFilterRequestType**](ResourceFilterRequestType.md) |  | [optional] 

## Methods

### NewGetResourceEvaluationFiltersResponseData

`func NewGetResourceEvaluationFiltersResponseData() *GetResourceEvaluationFiltersResponseData`

NewGetResourceEvaluationFiltersResponseData instantiates a new GetResourceEvaluationFiltersResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetResourceEvaluationFiltersResponseDataWithDefaults

`func NewGetResourceEvaluationFiltersResponseDataWithDefaults() *GetResourceEvaluationFiltersResponseData`

NewGetResourceEvaluationFiltersResponseDataWithDefaults instantiates a new GetResourceEvaluationFiltersResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GetResourceEvaluationFiltersResponseData) GetAttributes() ResourceFilterAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GetResourceEvaluationFiltersResponseData) GetAttributesOk() (*ResourceFilterAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GetResourceEvaluationFiltersResponseData) SetAttributes(v ResourceFilterAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *GetResourceEvaluationFiltersResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *GetResourceEvaluationFiltersResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GetResourceEvaluationFiltersResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GetResourceEvaluationFiltersResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GetResourceEvaluationFiltersResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *GetResourceEvaluationFiltersResponseData) GetType() ResourceFilterRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GetResourceEvaluationFiltersResponseData) GetTypeOk() (*ResourceFilterRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GetResourceEvaluationFiltersResponseData) SetType(v ResourceFilterRequestType)`

SetType sets Type field to given value.

### HasType

`func (o *GetResourceEvaluationFiltersResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


