---
page_title: "oneuptime_llm_provider Resource - oneuptime"
subcategory: "AI"
description: |-
  Manage LLM Provider configurations. Connect to OpenAI, Azure OpenAI, Anthropic, Groq, Mistral, Ollama, OpenAI-compatible servers (e.g. vLLM, LocalAI), or other LLM providers to enable AI features.
---

# oneuptime_llm_provider (Resource)

Manage LLM Provider configurations. Connect to OpenAI, Azure OpenAI, Anthropic, Groq, Mistral, Ollama, OpenAI-compatible servers (e.g. vLLM, LocalAI), or other LLM providers to enable AI features.

## Example Usage

```terraform
resource "oneuptime_llm_provider" "example" {
  llm_type    = "OpenAI"
  name        = "Example llm provider"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `llm_type` (String) The type of LLM provider (OpenAI, Azure OpenAI, Anthropic, Groq, Mistral, Ollama, OpenAICompatible, etc.). Allowed values: `OpenAI`, `AzureOpenAI`, `Anthropic`, `Groq`, `Mistral`, `Ollama`, `OpenAICompatible`.
- `name` (String) A friendly name for this LLM configuration.

### Optional

- `additional_params` (String) Optional JSON object with extra parameters sent directly to the provider API. These are merged last and override any defaults. Read only by Project Owners and Project Admins, like the API key. A JSON value: write it with `jsonencode()`.
- `api_key` (String, Sensitive) The API key for the LLM provider. Required for OpenAI, Azure OpenAI / Microsoft Foundry (one of the resource's keys), Anthropic, Groq, and Mistral.
- `base_url` (String) The base URL for the LLM API. Required for Azure OpenAI / Microsoft Foundry (the resource's endpoint, such as https://<resource>.openai.azure.com/openai/v1), Ollama and OpenAI-compatible servers, optional for others. The API key and the Additional Parameters are sent to it, so only Project Owners and Project Admins can change it. Everyone who may read the project's settings can read it, so never put a key, a token or a password in it: use the API Key.
- `description` (String) Description of this LLM configuration.
- `fast_model_name` (String) A smaller, cheaper model of the same provider for short calls, such as classifying an investigation or titling a conversation (e.g., gpt-5.1-mini, claude-haiku-5-5). Optional: left empty, those calls use the Model Name.
- `is_default` (Boolean) Is this the default LLM provider for the project? When set, the global LLM provider will not be used. Defaults to `false`.
- `model_name` (String) The model to use (e.g., gpt-5.1, claude-sonnet-5-5, llama3.1). For Azure OpenAI / Microsoft Foundry, the deployment's name. Optional: left empty, the provider's default model is used, and an OpenAI-compatible server is asked for the first model it lists.
- `request_timeout_in_seconds` (Number) How long to wait for the provider to answer one request, in seconds (10 to 3600). Leave empty for the default: 120 seconds, or 300 for Ollama. Raise it for a slow or self-hosted model. However high it is, a draft, an explanation or a rule that someone asks for gets at most 4 minutes, and a workflow's Generate Text with AI at most one.

### Read-Only

- `cost_per_million_tokens_in_usd_cents` (Number) Cost per million tokens in USD cents. Used for billing when using global LLM providers.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `fast_model_cost_per_million_tokens_in_usd_cents` (Number) Cost per million tokens of calls on the Fast Model Name, in USD cents. Used for billing on global providers. Empty: the Cost Per Million Tokens.
- `has_additional_params` (Boolean) Whether Additional Parameters are saved. Worked out from the parameters on every read.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this LLM belongs to. If null, it is a global LLM. The ID of a `oneuptime_project`.
- `slug` (String) Friendly globally unique name for your object.

## Import

Import an existing llm provider by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_llm_provider.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_llm_provider.example <id>
```
