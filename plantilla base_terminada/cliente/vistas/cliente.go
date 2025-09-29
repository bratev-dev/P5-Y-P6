package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	pb "servidor.local/grpc-servidor/serviciosCancion" // ruta generada por protoc
)

func main() {
	// Conectar al servidor gRPC (localhost:50053)
	conn, err := grpc.Dial("localhost:50053", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("Error al conectar con el servidor: %v", err)
		return
	}
	defer conn.Close()

	// Crear cliente
	c := pb.NewServiciosCancionesClient(conn)

	// Contexto con timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	//Se captura el titulo de la canción a buscar
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("\nIngrese el titulo de la canción a buscar:")
	tituloLeido, _ := reader.ReadString('\n')
	tituloLeido = strings.TrimSpace(tituloLeido)

	//Se crea un objeto de tipo DTO que contiene el título de la canción a buscar
	objPeticion := &pb.PeticionDTO{Titulo: tituloLeido}

	// Llamada al procedimiento remoto buscarCancion
	res, err := c.BuscarCancion(ctx, objPeticion)
	if err != nil {
		fmt.Printf("Error en la llamada gRPC: %v", err)
	}
	// Impresión de la respuesta
	fmt.Printf("Mensaje: %s", res.Mensaje)
	fmt.Printf(" Código: %d", res.Codigo)
	if res.Codigo == 200 {
		fmt.Printf(" Canción: %s, Tamaño: %d, URL: %s, Activada: %v",
			res.ObjCancion.Titulo,
			res.ObjCancion.Tamanio,
			res.ObjCancion.Url,
			res.ObjCancion.EsActivada)
	}
}
