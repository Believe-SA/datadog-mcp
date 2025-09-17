# CustomConnectionAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | The name of the custom connection. | [optional] 
**OnPremRunner** | Pointer to [**CustomConnectionAttributesOnPremRunner**](CustomConnectionAttributesOnPremRunner.md) |  | [optional] 

## Methods

### NewCustomConnectionAttributes

`func NewCustomConnectionAttributes() *CustomConnectionAttributes`

NewCustomConnectionAttributes instantiates a new CustomConnectionAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomConnectionAttributesWithDefaults

`func NewCustomConnectionAttributesWithDefaults() *CustomConnectionAttributes`

NewCustomConnectionAttributesWithDefaults instantiates a new CustomConnectionAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *CustomConnectionAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CustomConnectionAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CustomConnectionAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CustomConnectionAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOnPremRunner

`func (o *CustomConnectionAttributes) GetOnPremRunner() CustomConnectionAttributesOnPremRunner`

GetOnPremRunner returns the OnPremRunner field if non-nil, zero value otherwise.

### GetOnPremRunnerOk

`func (o *CustomConnectionAttributes) GetOnPremRunnerOk() (*CustomConnectionAttributesOnPremRunner, bool)`

GetOnPremRunnerOk returns a tuple with the OnPremRunner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnPremRunner

`func (o *CustomConnectionAttributes) SetOnPremRunner(v CustomConnectionAttributesOnPremRunner)`

SetOnPremRunner sets OnPremRunner field to given value.

### HasOnPremRunner

`func (o *CustomConnectionAttributes) HasOnPremRunner() bool`

HasOnPremRunner returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


