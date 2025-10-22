import { Sha256 } from "https://esm.sh/@aws-crypto/sha256-js";

async function get_challenge() {
    const response = await fetch('/challenge');
    if (!response.ok) {
        throw new Error(`HTTP error! Status: ${response.status}`);
    }
    return await response.json();
}

function toSHA256(text) {
    let hash = new Sha256();
    hash.update(text);
    return hash.digest();
}

//1. Check if have credentials
//2. If have, redirect. If don't have,
//   get challenger.
try {
    let chall_json = await get_challenge();
    
    let nonce = chall_json.nonce;
    let difficulty = chall_json.difficulty;
}
catch (error) {
    console.error(error);
}

//3. Solve challenger.
//4. Send solution
//5. Get credentials.
//6. Redirect.
