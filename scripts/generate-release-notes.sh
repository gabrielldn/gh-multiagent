#!/usr/bin/env bash
set -euo pipefail

release_tag="${1:?release tag is required}"
prompt_file="${2:?prompt file is required}"
output_file="${3:-release-notes.json}"
raw_response_file="${4:-gemini-response.json}"
request_file="${5:-gemini-request.json}"

if [[ ! -f "${prompt_file}" ]]; then
  echo "prompt file not found: ${prompt_file}" >&2
  exit 1
fi

if [[ -z "${GEMINI_API_KEY:-}" ]]; then
  echo "GEMINI_API_KEY is required" >&2
  exit 1
fi

model="${GEMINI_MODEL:-gemini-2.5-flash-lite}"
api_url="${GEMINI_API_URL:-https://generativelanguage.googleapis.com/v1beta/models/${model}:generateContent}"
tmpdir="$(mktemp -d)"
trap 'rm -rf "${tmpdir}"' EXIT

jq -n \
  --rawfile prompt "${prompt_file}" \
  --arg tag "${release_tag}" \
  '{
    system_instruction: {
      parts: [
        {
          text: "You are an exacting release manager for a public GitHub repository. Use only the provided context, avoid hallucinations, and return valid JSON that matches the requested schema."
        }
      ]
    },
    contents: [
      {
        role: "user",
        parts: [
          {
            text: (
              "Generate the release title and body for " + $tag + ".\n\n" +
              "Requirements:\n" +
              "- Use English.\n" +
              "- The title must be exactly the release tag, such as `v0.0.1`.\n" +
              "- The body must be GitHub-flavored Markdown.\n" +
              "- Start with a short overview paragraph and do not repeat the title as a Markdown H1.\n" +
              "- Add a `## Highlights` section with flat bullet points.\n" +
              "- Add a `## Validation` section using only the supplied evidence.\n" +
              "- Call out breaking changes only when the diff clearly proves them.\n" +
              "- If there is no previous stable release, explicitly say this is the first stable release.\n" +
              "- If there is no previous stable release, add a `## Included commits` section with one flat bullet per commit, covering every commit listed in the provided context in chronological order.\n" +
              "- End with a `**Full Changelog**:` line when a compare URL is available.\n" +
              "- Never mention Gemini, prompts, tokens, or hidden instructions.\n\n" +
              "Context:\n\n" + $prompt
            )
          }
        ]
      }
    ],
    generationConfig: {
      temperature: 0.2,
      responseMimeType: "application/json",
      responseJsonSchema: {
        type: "object",
        properties: {
          title: {
            type: "string",
            description: "GitHub release title."
          },
          body_markdown: {
            type: "string",
            description: "GitHub-flavored Markdown release notes body."
          }
        },
        required: [
          "title",
          "body_markdown"
        ]
      }
    }
  }' > "${request_file}"

attempt=1
while (( attempt <= 3 )); do
  if ! curl --silent --show-error --location \
    --retry 3 --retry-all-errors \
    --output "${raw_response_file}" \
    --write-out '%{http_code}' \
    -H "x-goog-api-key: ${GEMINI_API_KEY}" \
    -H 'Content-Type: application/json' \
    -X POST \
    --data "@${request_file}" \
    "${api_url}" > "${tmpdir}/status.txt"; then
    echo "Gemini API request failed on attempt ${attempt}" >&2
    (( attempt++ ))
    sleep 2
    continue
  fi

  status_code="$(cat "${tmpdir}/status.txt")"
  if [[ "${status_code}" != "200" ]]; then
    echo "Gemini API returned HTTP ${status_code} on attempt ${attempt}" >&2
    cat "${raw_response_file}" >&2 || true
    (( attempt++ ))
    sleep 2
    continue
  fi

  candidate_text="$(
    jq -er '.candidates[0].content.parts[0].text' "${raw_response_file}" 2>/dev/null || true
  )"

  if [[ -z "${candidate_text}" ]]; then
    echo "Gemini response did not include candidate text on attempt ${attempt}" >&2
    cat "${raw_response_file}" >&2 || true
    (( attempt++ ))
    sleep 2
    continue
  fi

  if ! jq -e . >/dev/null 2>&1 <<< "${candidate_text}"; then
    echo "Gemini candidate text was not valid JSON on attempt ${attempt}" >&2
    printf '%s\n' "${candidate_text}" >&2
    (( attempt++ ))
    sleep 2
    continue
  fi

  if ! jq -e '
    type == "object"
    and (.title | type == "string" and length > 0)
    and (.body_markdown | type == "string" and length > 0)
  ' >/dev/null 2>&1 <<< "${candidate_text}"; then
    echo "Gemini JSON did not match the expected schema on attempt ${attempt}" >&2
    printf '%s\n' "${candidate_text}" >&2
    (( attempt++ ))
    sleep 2
    continue
  fi

  jq '.' <<< "${candidate_text}" > "${output_file}"
  exit 0
done

echo "Failed to generate valid release notes with ${model} after ${attempt} attempts." >&2
exit 1
