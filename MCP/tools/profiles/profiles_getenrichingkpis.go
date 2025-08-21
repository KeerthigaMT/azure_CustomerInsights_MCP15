package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/customerinsightsmanagementclient/mcp-server/config"
	"github.com/customerinsightsmanagementclient/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func Profiles_getenrichingkpisHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		resourceGroupNameVal, ok := args["resourceGroupName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: resourceGroupName"), nil
		}
		resourceGroupName, ok := resourceGroupNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: resourceGroupName"), nil
		}
		hubNameVal, ok := args["hubName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: hubName"), nil
		}
		hubName, ok := hubNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: hubName"), nil
		}
		profileNameVal, ok := args["profileName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: profileName"), nil
		}
		profileName, ok := profileNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: profileName"), nil
		}
		subscriptionIdVal, ok := args["subscriptionId"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: subscriptionId"), nil
		}
		subscriptionId, ok := subscriptionIdVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: subscriptionId"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["api-version"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("api-version=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/subscriptions/%s/resourceGroups/%s/providers/Microsoft.CustomerInsights/hubs/%s/profiles/%s/getEnrichingKpis%s", cfg.BaseURL, resourceGroupName, hubName, profileName, subscriptionId, queryString)
		req, err := http.NewRequest("POST", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// No authentication required for this endpoint
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateProfiles_getenrichingkpisTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_subscriptions_subscriptionId_resourceGroups_resourceGroupName_providers_Microsoft.CustomerInsights_hubs_hubName_profiles_profileName_getEnrichingKpis",
		mcp.WithDescription("Gets the KPIs that enrich the profile Type identified by the supplied name. Enrichment happens through participants of the Interaction on an Interaction KPI and through Relationships for Profile KPIs."),
		mcp.WithString("resourceGroupName", mcp.Required(), mcp.Description("The name of the resource group.")),
		mcp.WithString("hubName", mcp.Required(), mcp.Description("The name of the hub.")),
		mcp.WithString("profileName", mcp.Required(), mcp.Description("The name of the profile.")),
		mcp.WithString("api-version", mcp.Required(), mcp.Description("Client Api Version.")),
		mcp.WithString("subscriptionId", mcp.Required(), mcp.Description("Gets subscription credentials which uniquely identify Microsoft Azure subscription. The subscription ID forms part of the URI for every service call.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Profiles_getenrichingkpisHandler(cfg),
	}
}
