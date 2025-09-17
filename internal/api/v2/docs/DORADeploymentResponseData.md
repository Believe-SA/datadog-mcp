# DORADeploymentResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the received DORA deployment event. | 
**Type** | Pointer to [**DORADeploymentType**](DORADeploymentType.md) |  | [optional] [default to DORA_DEPLOYMENT]

## Methods

### NewDORADeploymentResponseData

`func NewDORADeploymentResponseData(id string, ) *DORADeploymentResponseData`

NewDORADeploymentResponseData instantiates a new DORADeploymentResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDORADeploymentResponseDataWithDefaults

`func NewDORADeploymentResponseDataWithDefaults() *DORADeploymentResponseData`

NewDORADeploymentResponseDataWithDefaults instantiates a new DORADeploymentResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DORADeploymentResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DORADeploymentResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DORADeploymentResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DORADeploymentResponseData) GetType() DORADeploymentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DORADeploymentResponseData) GetTypeOk() (*DORADeploymentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DORADeploymentResponseData) SetType(v DORADeploymentType)`

SetType sets Type field to given value.

### HasType

`func (o *DORADeploymentResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


