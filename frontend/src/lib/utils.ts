const baseURL = "http://localhost:8080/api/";
export async function pullDataFromBackend() {
  try {
    const response = await fetch(baseURL, { method: "GET" });
    const data = await response.json();
    return data;
  } catch (error) {
    console.error("Error fetching data from backend:", error);
    throw error;
  }
}
