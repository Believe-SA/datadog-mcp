# DORAFailureResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the received DORA failure event. | 
**Type** | Pointer to [**DORAFailureType**](DORAFailureType.md) |  | [optional] [default to DORA_FAILURE]

## Methods

### NewDORAFailureResponseData

`func NewDORAFailureResponseData(id string, ) *DORAFailureResponseData`

NewDORAFailureResponseData instantiates a new DORAFailureResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDORAFailureResponseDataWithDefaults

`func NewDORAFailureResponseDataWithDefaults() *DORAFailureResponseData`

NewDORAFailureResponseDataWithDefaults instantiates a new DORAFailureResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DORAFailureResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DORAFailureResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DORAFailureResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DORAFailureResponseData) GetType() DORAFailureType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DORAFailureResponseData) GetTypeOk() (*DORAFailureType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DORAFailureResponseData) SetType(v DORAFailureType)`

SetType sets Type field to given value.

### HasType

`func (o *DORAFailureResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


