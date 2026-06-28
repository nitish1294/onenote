async function loadMessage(){

    const response = await fetch("/api/hello");

    const data = await response.json();

    document.getElementById("message").innerHTML = data.message;

}