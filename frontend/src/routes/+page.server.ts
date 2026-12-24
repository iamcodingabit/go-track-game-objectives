import type {  Actions, PageServerLoad } from "./$types";


export const load: PageServerLoad = async ({ fetch }) => {
    let response = await fetch("http://localhost:8080/api/games");
    let games = await response.json();

    return  {
        games: games
    }
}

export const actions = {
    create: async ({request}) => {
        const data = await request.formData();
        const title = String(data.get('title'));
        const genre = String(data.get('genre'));

        const response = await fetch("http://localhost:8080/api/game", {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({title, genre})
        })

        if (response.ok) {
            const result = await response.json();
            console.log('Success:', result);
        }
    },
    delete: async({request}) => {
        const data = await request.formData();
        const id = Number(data.get('id'));

        const response = await fetch(`http://localhost:8080/api/game/${id}`, {
            method: 'DELETE',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({id})
        })

        if (response.ok) {
            const result = await response.json();
            console.log('Success:', result);
        }
    }
} satisfies Actions;