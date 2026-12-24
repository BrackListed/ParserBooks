import axios from "axios"
import { useEffect } from "react"
import FullCalendar from "@/assets/Calendar"

export function ServiceM8(){

    useEffect(() => {
        const fetchDispatchBoard = async() => {
            const result = await axios.get("http://localhost:8080/get/dispatch-board")
            console.log(result.data)
        }
        fetchDispatchBoard()
    }, [])
    return(
        <div>
            <FullCalendar></FullCalendar>
        </div>
    )
}