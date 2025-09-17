# ScalarResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ScalarFormulaResponseAtrributes**](ScalarFormulaResponseAtrributes.md) |  | [optional] 
**Type** | Pointer to [**ScalarFormulaResponseType**](ScalarFormulaResponseType.md) |  | [optional] [default to SCALAR_RESPONSE]

## Methods

### NewScalarResponse

`func NewScalarResponse() *ScalarResponse`

NewScalarResponse instantiates a new ScalarResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalarResponseWithDefaults

`func NewScalarResponseWithDefaults() *ScalarResponse`

NewScalarResponseWithDefaults instantiates a new ScalarResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ScalarResponse) GetAttributes() ScalarFormulaResponseAtrributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ScalarResponse) GetAttributesOk() (*ScalarFormulaResponseAtrributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ScalarResponse) SetAttributes(v ScalarFormulaResponseAtrributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ScalarResponse) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *ScalarResponse) GetType() ScalarFormulaResponseType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScalarResponse) GetTypeOk() (*ScalarFormulaResponseType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScalarResponse) SetType(v ScalarFormulaResponseType)`

SetType sets Type field to given value.

### HasType

`func (o *ScalarResponse) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


